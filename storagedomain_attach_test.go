package ovirtclient_test

import (
	"testing"

	ovirtclient "github.com/ovirt/go-ovirt-client/v3"
)

func TestStorageDomainAttachLifecycle(t *testing.T) {
	t.Parallel()
	helper := getHelper(t)
	client := helper.GetClient()

	dcs, err := client.ListDatacenters()
	if err != nil {
		t.Fatalf("failed to list datacenters: %v", err)
	}
	if len(dcs) == 0 {
		t.Skip("no datacenters available")
	}
	dcID := dcs[0].ID()

	var sdID ovirtclient.StorageDomainID
	if _, isMock := client.(ovirtclient.MockClient); isMock {
		sdID = helper.GetStorageDomainID()
	} else {
		sds, err := client.ListStorageDomains()
		if err != nil {
			t.Fatalf("failed to list storage domains: %v", err)
		}
		for _, sd := range sds {
			if sd.Status() == ovirtclient.StorageDomainStatusUnattached {
				sdID = sd.ID()
				break
			}
		}
		if sdID == "" {
			t.Skip("no unattached storage domain available")
		}
	}

	if err := client.AttachStorageDomain(dcID, sdID); err != nil {
		t.Fatalf("failed to attach storage domain: %v", err)
	}
	t.Cleanup(func() {
		_ = client.DeactivateStorageDomain(dcID, sdID)
		if err := client.DetachStorageDomain(dcID, sdID); err != nil && !ovirtclient.HasErrorCode(err, ovirtclient.ENotFound) {
			t.Errorf("failed to detach storage domain %s from %s: %v", sdID, dcID, err)
		}
	})
	if err := client.DeactivateStorageDomain(dcID, sdID); err != nil {
		t.Fatalf("failed to deactivate storage domain: %v", err)
	}
	if err := client.ActivateStorageDomain(dcID, sdID); err != nil {
		t.Fatalf("failed to activate storage domain: %v", err)
	}
	if err := client.DeactivateStorageDomain(dcID, sdID); err != nil {
		t.Fatalf("failed to deactivate storage domain before detach: %v", err)
	}
	if err := client.DetachStorageDomain(dcID, sdID); err != nil {
		t.Fatalf("failed to detach storage domain: %v", err)
	}
	if _, isMock := client.(ovirtclient.MockClient); isMock {
		sd, err := client.GetStorageDomain(sdID)
		if err != nil {
			t.Fatalf("failed to get storage domain after detach: %v", err)
		}
		if sd.Status() != ovirtclient.StorageDomainStatusUnattached {
			t.Fatalf("expected unattached status after detach, got %q", sd.Status())
		}
	}
}
