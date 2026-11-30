package v1alpha1

import (
	"reflect"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/utils/ptr"
)

func TestSetControllerManaged(t *testing.T) {
	type args struct {
		obj LabelHolder
	}
	tests := []struct {
		name string
		args args
		want LabelHolder
	}{
		{
			name: "no labels",
			args: args{
				obj: &corev1.Secret{},
			},
			want: &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						LabelControllerManaged: "1",
					},
				},
			},
		},
		{
			name: "has labels",
			args: args{
				obj: &corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{
						Labels: map[string]string{
							"KEY": "VAL",
						},
					},
				},
			},
			want: &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"KEY":                  "VAL",
						LabelControllerManaged: "1",
					},
				},
			},
		},
		{
			name: "has managed labels with other value",
			args: args{
				obj: &corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{
						Labels: map[string]string{
							LabelControllerManaged: "0",
						},
					},
				},
			},
			want: &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						LabelControllerManaged: "1",
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SetControllerManaged(tt.args.obj)
			if !reflect.DeepEqual(tt.args.obj, tt.want) {
				t.Errorf("SetControllerManaged() = %v, want %v", tt.args.obj, tt.want)
			}
		})
	}
}

func TestSetOwnerReferenceIfNotKeepPolicy(t *testing.T) {
	validScheme := runtime.NewScheme()
	utilruntime.Must(AddToScheme(validScheme))
	invalidScheme := runtime.NewScheme()

	owner := func(ann map[string]string) *Workspace {
		return &Workspace{
			TypeMeta:   metav1.TypeMeta{APIVersion: GroupVersion.String(), Kind: "Workspace"},
			ObjectMeta: metav1.ObjectMeta{Name: "ws1", Namespace: "cosmo-user-tom", UID: "ws1-uid", Annotations: ann},
		}
	}
	ownerRef := metav1.OwnerReference{
		APIVersion:         GroupVersion.String(),
		Kind:               "Workspace",
		Name:               "ws1",
		UID:                "ws1-uid",
		Controller:         ptr.To(true),
		BlockOwnerDeletion: ptr.To(true),
	}
	otherRef := metav1.OwnerReference{APIVersion: "v1", Kind: "ConfigMap", Name: "other", UID: "other-uid"}
	keep := map[string]string{ResourceAnnKeyDeletePolicy: ResourceAnnEnumDeletePolicyKeep}

	tests := []struct {
		name     string
		owner    *Workspace
		objRefs  []metav1.OwnerReference
		scheme   *runtime.Scheme
		wantRefs []metav1.OwnerReference
		wantErr  bool
	}{
		{
			name:     "nil scheme does nothing",
			owner:    owner(nil),
			scheme:   nil,
			wantRefs: nil,
		},
		{
			name:     "set owner reference",
			owner:    owner(nil),
			scheme:   validScheme,
			wantRefs: []metav1.OwnerReference{ownerRef},
		},
		{
			name:     "remove owner reference if owner has keep policy",
			owner:    owner(keep),
			objRefs:  []metav1.OwnerReference{otherRef, ownerRef},
			scheme:   validScheme,
			wantRefs: []metav1.OwnerReference{otherRef},
		},
		{
			name:    "invalid scheme",
			owner:   owner(nil),
			scheme:  invalidScheme,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj := &Instance{ObjectMeta: metav1.ObjectMeta{Name: "inst1", Namespace: "cosmo-user-tom", OwnerReferences: tt.objRefs}}
			err := SetOwnerReferenceIfNotKeepPolicy(tt.owner, obj, tt.scheme)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SetOwnerReferenceIfNotKeepPolicy() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(obj.GetOwnerReferences(), tt.wantRefs) {
				t.Errorf("SetOwnerReferenceIfNotKeepPolicy() refs = %v, want %v", obj.GetOwnerReferences(), tt.wantRefs)
			}
		})
	}
}
