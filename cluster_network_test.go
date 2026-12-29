package ovirtclient_test

import (
	"fmt"
	"testing"

	ovirtclient "github.com/ovirt/go-ovirt-client/v3"
)

func TestUpdateVNICProfile(t *testing.T) {
	t.Parallel()
	helper := getHelper(t)
	client := helper.GetClient()

	networks, err := client.ListNetworks()
	if err != nil || len(networks) == 0 {
		t.Fatalf("failed to list networks: %v", err)
	}
	networkID := networks[0].ID()

	name := fmt.Sprintf("vnic-upd-%s", helper.GenerateRandomID(5))
	profile, err := client.CreateVNICProfile(name, networkID, nil)
	if err != nil {
		t.Fatalf("failed to create VNIC profile: %v", err)
	}
	t.Cleanup(func() {
		_ = profile.Remove()
	})

	newName := name + "-renamed"
	updated, err := client.UpdateVNICProfile(
		profile.ID(),
		ovirtclient.UpdateVNICProfileParams().WithName(newName).WithDescription("updated"),
	)
	if err != nil {
		t.Fatalf("failed to update VNIC profile: %v", err)
	}
	if updated.Name() != newName {
		t.Fatalf("expected updated name %q, got %q", newName, updated.Name())
	}
}

func TestClusterNetworks(t *testing.T) {
	t.Parallel()
	helper := getHelper(t)
	client := helper.GetClient()

	clusterID := helper.GetClusterID()
	allNetworks, err := client.ListNetworks()
	if err != nil || len(allNetworks) == 0 {
		t.Fatalf("failed to list networks: %v", err)
	}
	attached, err := client.ListClusterNetworks(clusterID)
	if err != nil {
		t.Fatalf("failed to list cluster networks: %v", err)
	}
	attachedSet := make(map[ovirtclient.NetworkID]bool, len(attached))
	var dcID ovirtclient.DatacenterID
	for _, n := range attached {
		attachedSet[n.ID()] = true
		if dcID == "" {
			dcID = n.DatacenterID()
		}
	}
	var networkID ovirtclient.NetworkID
	for _, n := range allNetworks {
		if !attachedSet[n.ID()] && (dcID == "" || n.DatacenterID() == dcID) {
			networkID = n.ID()
			break
		}
	}
	if networkID == "" {
		t.Skip("no compatible unattached network available for cluster")
	}

	if err := client.AddClusterNetwork(clusterID, networkID); err != nil {
		t.Fatalf("failed to add cluster network: %v", err)
	}
	t.Cleanup(func() {
		if err := client.RemoveClusterNetwork(clusterID, networkID); err != nil && !ovirtclient.HasErrorCode(err, ovirtclient.ENotFound) {
			t.Errorf("failed to remove cluster network %s from %s: %v", networkID, clusterID, err)
		}
	})
	networks, err := client.ListClusterNetworks(clusterID)
	if err != nil {
		t.Fatalf("failed to list cluster networks: %v", err)
	}
	found := false
	for _, n := range networks {
		if n.ID() == networkID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected network %s in cluster %s networks", networkID, clusterID)
	}

	if err := client.RemoveClusterNetwork(clusterID, networkID); err != nil {
		t.Fatalf("failed to remove cluster network: %v", err)
	}
}
