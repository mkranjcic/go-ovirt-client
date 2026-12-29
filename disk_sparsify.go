package ovirtclient

import (
	"fmt"
)

func (o *oVirtClient) SparsifyDisk(diskID DiskID, retries ...RetryStrategy) error {
	retries = defaultRetries(retries, defaultWriteTimeouts(o))
	if diskID == "" {
		return newError(EBadArgument, "disk ID cannot be empty")
	}

	if err := retry(
		fmt.Sprintf("sparsifying disk %s", diskID),
		o.logger,
		retries,
		func() error {
			_, err := o.conn.SystemService().DisksService().DiskService(string(diskID)).Sparsify().Send()
			return err
		},
	); err != nil {
		return err
	}
	_, err := o.WaitForDiskOK(diskID, retries...)
	return err
}

func (m *mockClient) SparsifyDisk(diskID DiskID, _ ...RetryStrategy) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	if diskID == "" {
		return newError(EBadArgument, "disk ID cannot be empty")
	}
	d, ok := m.disks[diskID]
	if !ok {
		return newError(ENotFound, "disk with ID %s not found", diskID)
	}
	if d.Status() != DiskStatusOK {
		return newError(EUnexpectedDiskStatus, "disk status is %s, not %s", d.Status(), DiskStatusOK)
	}
	if d.Shareable() {
		return newError(EUnsupported, "cannot sparsify shareable disk %s", diskID)
	}
	if m.vmDiskAttachmentsByDisk[diskID] != nil {
		return newError(EConflict, "cannot sparsify attached disk %s", diskID)
	}
	return nil
}
