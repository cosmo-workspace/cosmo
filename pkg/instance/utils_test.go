package instance

import (
	"testing"
)

func Test_InstanceResourceName(t *testing.T) {
	type args struct {
		instanceName string
		resourceName string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "fix",
			args: args{
				instanceName: "inst",
				resourceName: "res",
			},
			want: "inst-res",
		},
		{
			name: "no fix",
			args: args{
				instanceName: "inst",
				resourceName: "inst-res",
			},
			want: "inst-res",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := InstanceResourceName(tt.args.instanceName, tt.args.resourceName); got != tt.want {
				t.Errorf("InstanceResourceName() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEqualInstanceResourceName(t *testing.T) {
	type args struct {
		instanceName string
		a            string
		b            string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "fix a",
			args: args{
				instanceName: "inst",
				a:            "inst-res",
				b:            "res",
			},
			want: true,
		},
		{
			name: "no fix",
			args: args{
				instanceName: "inst",
				a:            "inst-res",
				b:            "inst-res",
			},
			want: true,
		},
		{
			name: "fix b",
			args: args{
				instanceName: "inst",
				a:            "res",
				b:            "inst-res",
			},
			want: true,
		},
		{
			name: "fix both",
			args: args{
				instanceName: "inst",
				a:            "res",
				b:            "res",
			},
			want: true,
		},
		{
			name: "no match",
			args: args{
				instanceName: "inst",
				a:            "instres",
				b:            "res",
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EqualInstanceResourceName(tt.args.instanceName, tt.args.a, tt.args.b); got != tt.want {
				t.Errorf("EqualInstanceResourceName() = %v, want %v", got, tt.want)
			}
		})
	}
}
