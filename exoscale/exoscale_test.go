package exoscale

import (
	"encoding/json"
	"net"
	"strings"
	"testing"

	v3 "github.com/exoscale/egoscale/v3"
)

func TestInstanceIPInJSON(t *testing.T) {
	tests := []struct {
		name     string
		publicIP net.IP
		want     string
	}{
		{"public IPv4", net.ParseIP("194.182.160.11"), `"ip":"194.182.160.11"`},
		{"no public IP", nil, `"ip":null`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fromList := fromListInstance(&v3.ListInstancesResponseInstances{PublicIP: test.publicIP})
			fromGet := fromInstance(&v3.Instance{PublicIP: test.publicIP})

			for _, instance := range []*Instance{fromList, fromGet} {
				data, err := json.Marshal(instance)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(data), test.want) {
					t.Errorf("JSON %s does not contain %s", data, test.want)
				}
			}
		})
	}
}
