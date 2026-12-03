package exoscale

import (
	"context"
	"fmt"
	"net"
	"strings"

	v3 "github.com/exoscale/egoscale/v3"
	"github.com/exoscale/egoscale/v3/credentials"
)

type APIAccess struct {
	Username string
	Zone     string
	Key      string
	Secret   string
	Creds    *credentials.Credentials
}

func NewAPIAccess(username, zone, key, secret string) *APIAccess {
	return &APIAccess{
		Username: username,
		Zone:     zone,
		Key:      key,
		Secret:   secret,
		Creds:    credentials.NewStaticCredentials(key, secret),
	}
}

type Instance struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Labels map[string]string `json:"labels"`
	IP     *string           `json:"ip"`
	State  string            `json:"state"`
}

func (a *APIAccess) GetClient() (*v3.Client, error) {
	return v3.NewClient(a.Creds, v3.ClientOptWithEndpoint(v3.Endpoint(fmt.Sprintf("https://api-%s.exoscale.com/v2", a.Zone))))
}

func (a *APIAccess) GetInstances() ([]*Instance, error) {
	client, err := a.GetClient()
	instances := make([]*Instance, 0)
	if err != nil {
		return nil, fmt.Errorf("create client: %w", err)
	}
	resp, err := client.ListInstances(context.Background())
	if err != nil {
		return nil, fmt.Errorf("list instancers: %w", err)
	}
	for _, instance := range resp.Instances {
		instances = append(instances, fromListInstance(&instance))
	}
	return instances, nil
}

type InstanceSelector = func(i *Instance) bool

func (a *APIAccess) GetMatchingInstances(pred InstanceSelector) ([]*Instance, error) {
	instances, err := a.GetInstances()
	if err != nil {
		return nil, fmt.Errorf("get instances: %w", err)
	}
	var matching []*Instance
	for _, instance := range instances {
		if pred(instance) {
			matching = append(matching, instance)
		}
	}
	return matching, nil
}

func (a *APIAccess) GetOwnInstances(username string) ([]*Instance, error) {
	return a.GetMatchingInstances(func(i *Instance) bool {
		if owner, ok := i.Labels["owner"]; ok {
			if owner == username {
				return true
			}
		}
		return false
	})
}

func (a *APIAccess) GetAuthorizedInstances(username string) ([]*Instance, error) {
	return a.GetMatchingInstances(func(i *Instance) bool {
		if authorized, ok := i.Labels["authorized"]; ok {
			for user := range strings.SplitSeq(authorized, ",") {
				if user == username {
					return true
				}
			}
		}
		return false
	})
}

func (a *APIAccess) GetInstance(id string) (*Instance, error) {
	client, err := a.GetClient()
	if err != nil {
		return nil, fmt.Errorf("create client: %w", err)
	}
	instance, err := client.GetInstance(context.Background(), v3.UUID(id))
	if err != nil {
		return nil, fmt.Errorf("get instance %s: %w", id, err)
	}
	return fromInstance(instance), nil
}

func (a *APIAccess) StartInstance(id string) error {
	client, err := a.GetClient()
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}
	_, err = client.StartInstance(context.Background(), v3.UUID(id), v3.StartInstanceRequest{})
	if err != nil {
		return fmt.Errorf("start instance %s: %w", id, err)
	}
	return nil
}

func (a *APIAccess) StopInstance(id string) error {
	client, err := a.GetClient()
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}
	_, err = client.StopInstance(context.Background(), v3.UUID(id))
	if err != nil {
		return fmt.Errorf("start instance %s: %w", id, err)
	}
	return nil
}

func fromListInstance(instance *v3.ListInstancesResponseInstances) *Instance {
	return &Instance{
		ID:     instance.ID.String(),
		Name:   instance.Name,
		Labels: instance.Labels,
		IP:     publicIPv4(instance.PublicIP),
		State:  string(instance.State),
	}
}

func fromInstance(instance *v3.Instance) *Instance {
	return &Instance{
		ID:     instance.ID.String(),
		Name:   instance.Name,
		Labels: instance.Labels,
		IP:     publicIPv4(instance.PublicIP),
		State:  string(instance.State),
	}
}

func publicIPv4(ip net.IP) *string {
	v4 := ip.To4()
	if v4 == nil {
		return nil
	}
	s := v4.String()
	return &s
}
