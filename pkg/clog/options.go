package clog

import "reflect"

// Redacted is the value logged in place of the value of a secret field.
const Redacted = "(redacted)"

// OptionsKeysAndValues returns the names and the values of the fields of the struct o, to log the options of a
// command. The value of a field with the tag `log:"secret"` is replaced by Redacted when it is set, so that keys and
// passwords are not logged. Only the fields of o itself are checked: the fields of a struct in o are not.
func OptionsKeysAndValues(o any) []any {
	rv := reflect.Indirect(reflect.ValueOf(o))
	rt := rv.Type()
	kv := make([]any, 0, rt.NumField()*2)
	for i := 0; i < rt.NumField(); i++ {
		f := rt.Field(i)
		if !f.IsExported() {
			continue
		}
		v := rv.Field(i)
		if f.Tag.Get("log") == "secret" && !v.IsZero() {
			kv = append(kv, f.Name, Redacted)
			continue
		}
		kv = append(kv, f.Name, v.Interface())
	}
	return kv
}
