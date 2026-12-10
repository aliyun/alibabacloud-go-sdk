// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteManagedCollectorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCollectorId(v string) *DeleteManagedCollectorResponseBody
	GetCollectorId() *string
	SetRequestId(v string) *DeleteManagedCollectorResponseBody
	GetRequestId() *string
	SetRevision(v int64) *DeleteManagedCollectorResponseBody
	GetRevision() *int64
	SetStatus(v string) *DeleteManagedCollectorResponseBody
	GetStatus() *string
}

type DeleteManagedCollectorResponseBody struct {
	// The instance identity of the managed Collector. This value is returned by the create operation. Use the same instance identity for query, update, and delete operations.
	//
	// example:
	//
	// mc-0123456789abcdef0123456789abcdef
	CollectorId *string `json:"collectorId,omitempty" xml:"collectorId,omitempty"`
	// The unique ID of the request, used to locate server-side requests and troubleshoot issues.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The instance revision number, which indicates the instance change revision accepted by the control plane. When updating the instance, pass the current value obtained from the query to expectedVersion.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
	// Instance status of the instance. Valid values:
	//
	// - Creating: The instance is being created.
	//
	// - Running: The instance is running.
	//
	// - Updating: The instance is being updated.
	//
	// - Failed: The instance failed.
	//
	// - Deleting: The instance is being deleted.
	//
	// - Deleted: The instance is deleted.
	//
	// Instance status returned after an operation is accepted does not indicate that the asynchronous deployment or cleanup is complete.
	//
	// example:
	//
	// Deleting
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s DeleteManagedCollectorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteManagedCollectorResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteManagedCollectorResponseBody) GetCollectorId() *string {
	return s.CollectorId
}

func (s *DeleteManagedCollectorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteManagedCollectorResponseBody) GetRevision() *int64 {
	return s.Revision
}

func (s *DeleteManagedCollectorResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DeleteManagedCollectorResponseBody) SetCollectorId(v string) *DeleteManagedCollectorResponseBody {
	s.CollectorId = &v
	return s
}

func (s *DeleteManagedCollectorResponseBody) SetRequestId(v string) *DeleteManagedCollectorResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteManagedCollectorResponseBody) SetRevision(v int64) *DeleteManagedCollectorResponseBody {
	s.Revision = &v
	return s
}

func (s *DeleteManagedCollectorResponseBody) SetStatus(v string) *DeleteManagedCollectorResponseBody {
	s.Status = &v
	return s
}

func (s *DeleteManagedCollectorResponseBody) Validate() error {
	return dara.Validate(s)
}
