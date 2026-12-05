package template

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/mattn/go-isatty"
	"github.com/sethvargo/go-password/password"
	"github.com/spf13/cobra"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/cli-runtime/pkg/printers"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	"github.com/cosmo-workspace/cosmo/pkg/cli"
	"github.com/cosmo-workspace/cosmo/pkg/template"
	"github.com/cosmo-workspace/cosmo/pkg/transformer"
)

type validateOption struct {
	*cli.RootOptions

	File               string
	RawVars            string
	DryrunOnClientSide bool

	input []byte
	tmpl  cosmov1alpha1.Template
	vars  map[string]string
}

func validateCmd(cmd *cobra.Command, cliOpt *cli.RootOptions) *cobra.Command {
	o := &validateOption{RootOptions: cliOpt}
	cmd.RunE = cli.ConnectErrorHandler(o)
	cmd.Args = cobra.NoArgs

	cmd.Flags().StringVarP(&o.File, "file", "f", "", "input COSMO Template file yaml path. when specified '-', input from Stdin")
	cmd.Flags().StringVar(&o.RawVars, "vars", "", "template vars. the format is VarName:VarValue. also it can be set multiple vars by conma separated list. (example: VAR1:VAL1,VAR2:VAL2)")
	cmd.Flags().BoolVar(&o.DryrunOnClientSide, "client", false, "dry-run on client-side. kubectl is required to be executable in PATH")

	return cmd
}

func (o *validateOption) Validate(cmd *cobra.Command, args []string) error {
	if err := o.RootOptions.Validate(cmd, args); err != nil {
		return err
	}
	if o.File == "" {
		return errors.New("--file is required")
	}
	return nil
}

func (o *validateOption) Complete(cmd *cobra.Command, args []string) error {
	// the dry-run uses the Kubernetes API, with or without -k
	o.UseKubeAPI = true
	if err := o.RootOptions.Complete(cmd, args); err != nil {
		return err
	}

	// load template
	var input []byte
	var err error
	if o.File == "-" {
		if isatty.IsTerminal(os.Stdin.Fd()) {
			return fmt.Errorf("no input via stdin")
		}
		// input data from stdin
		input, err = io.ReadAll(cmd.InOrStdin())
		if err != nil {
			return fmt.Errorf("failed to read input: %w", err)
		}

	} else {
		input, err = os.ReadFile(o.File)
		if err != nil {
			return fmt.Errorf("failed to read input file: %w", err)
		}
	}

	if len(input) == 0 {
		return fmt.Errorf("no input")
	}
	o.Logr.DebugAll().Info(string(input))
	o.input = input

	// unmarshal to Template struct
	var tmpl cosmov1alpha1.Template
	if err := yaml.Unmarshal(input, &tmpl); err != nil {
		return fmt.Errorf("failed to unmarshal yaml: %w", err)
	}
	o.tmpl = tmpl

	// parse vars
	vars := make(map[string]string)
	if o.RawVars != "" {
		varAndVals := strings.Split(o.RawVars, ",")
		for _, v := range varAndVals {
			varAndVal := strings.Split(v, ":")
			if len(varAndVal) != 2 {
				return fmt.Errorf("vars format error: vars %s must be 'VAR:VAL'", v)
			}
			vars[template.FixupTemplateVarKey(varAndVal[0])] = varAndVal[1]
		}
	}

	// a var is the same with or without the braces, as in the webhook
	for _, rqvar := range tmpl.Spec.RequiredVars {
		key := template.FixupTemplateVarKey(rqvar.Var)
		if _, exist := vars[key]; !exist {
			if rqvar.Default == "" {
				return fmt.Errorf("required vars not given. set --vars %s:<TEST_VAR>", rqvar.Var)
			} else {
				vars[key] = rqvar.Default
			}
		}
	}
	o.vars = vars

	cmd.SilenceErrors = true
	cmd.SilenceUsage = true
	return nil
}

func (o *validateOption) RunE(cmd *cobra.Command, args []string) error {
	if err := o.Validate(cmd, args); err != nil {
		return fmt.Errorf("validation error: %w", err)
	}
	if err := o.Complete(cmd, args); err != nil {
		return fmt.Errorf("invalid options: %w", err)
	}

	ctx, cancel := context.WithTimeout(o.Ctx, time.Second*10)
	defer cancel()

	o.Logr.Info("smoke test: dryrun apply template")
	_, tmplUnst, err := template.StringToUnstructured(string(o.input))
	if err != nil {
		return err
	}
	if err := o.dryrunApplyOnServer(ctx, tmplUnst); err != nil {
		return err
	}

	// gen dummy instance sufix
	g, err := password.NewGenerator(&password.GeneratorInput{Symbols: "", Digits: ""})
	if err != nil {
		return fmt.Errorf("failed to create password generator: %w", err)
	}

	sufix, err := g.Generate(8, 0, 0, true, true)
	if err != nil {
		return fmt.Errorf("failed to generate random string: %w", err)
	}

	dummyInst := cosmov1alpha1.Instance{}
	dummyInst.SetName(fmt.Sprintf("cosmoctl-validate-%s", sufix))
	dummyInst.SetNamespace("default")
	dummyInst.SetUID(types.UID(sufix))
	dummyInst.Spec.Vars = o.vars

	o.Logr.Info("smoke test: create dummy instance to apply each resources", "instance", dummyInst.GetName())
	o.Logr.Debug().DumpObject(o.KosmoClient.Scheme(), &dummyInst, "test instance")

	builts, err := template.BuildObjects(o.tmpl.Spec, &dummyInst, "dummy.example.com")
	if err != nil {
		return fmt.Errorf("failed to build test instance: %w", err)
	}
	// only apply MetadataTransformer
	ts := []transformer.Transformer{transformer.NewMetadataTransformer(&dummyInst, o.KosmoClient.Scheme(), template.IsDisableNamePrefix(&o.tmpl))}
	builts, err = transformer.ApplyTransformers(ctx, ts, builts)
	if err != nil {
		return fmt.Errorf("failed to transform objects: %w", err)
	}

	w := printers.GetNewTabWriter(cmd.OutOrStdout())
	defer w.Flush()
	columnNames := []string{"APIVERSION", "KIND", "NAME", "RESULT", "MESSAGE"}
	fmt.Fprintf(w, "%s\n", strings.Join(columnNames, "\t"))

	for _, built := range builts {
		o.Logr.Info("smoke test: dryrun applying dummy resource",
			"apiVersion", built.GetAPIVersion(), "kind", built.GetKind())

		o.Logr.Debug().DumpObject(o.KosmoClient.Scheme(), &built, "validating object")
		if o.DryrunOnClientSide {
			err = o.kubectlDryrunApplyOnClient(ctx, &built)
		} else {
			err = o.dryrunApplyOnServer(ctx, &built)
		}
		rowdata := resultRow(built.GetAPIVersion(), built.GetKind(), built.GetName(), err)
		fmt.Fprintf(w, "%s\n", strings.Join(rowdata, "\t"))
	}

	return nil
}

func (o *validateOption) dryrunApplyOnServer(ctx context.Context, obj client.Object) error {
	options := &client.PatchOptions{
		FieldManager: "cosmoctl-validate",
		Force:        ptr.To(true),
		DryRun:       []string{metav1.DryRunAll},
	}

	if err := o.KosmoClient.Patch(ctx, obj, client.Apply, options); err != nil {
		return fmt.Errorf("dryrun failed: %w", err)
	}
	return nil
}

func (o *validateOption) kubectlDryrunApplyOnClient(ctx context.Context, obj runtime.Object) error {
	b, err := yaml.Marshal(obj)
	if err != nil {
		return err
	}
	buf := bytes.NewBuffer(b)

	cmd := exec.CommandContext(ctx, "kubectl", "apply", "--dry-run=client", "-f", "-")
	cmd.Stdin = buf

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to exec kubectl: %w : %s", err, out)
	}
	return nil
}

func resultRow(apiVersion, kind, name string, err error) []string {
	var result, errMsg string
	if err == nil {
		result = "OK"
	} else {
		result = "NG"
		errMsg = err.Error()
	}
	return []string{apiVersion, kind, name, result, errMsg}
}
