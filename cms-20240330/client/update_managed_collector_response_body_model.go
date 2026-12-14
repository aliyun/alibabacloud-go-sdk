// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateManagedCollectorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCollectorId(v string) *UpdateManagedCollectorResponseBody
	GetCollectorId() *string
	SetRequestId(v string) *UpdateManagedCollectorResponseBody
	GetRequestId() *string
	SetRevision(v int64) *UpdateManagedCollectorResponseBody
	GetRevision() *int64
	SetStatus(v string) *UpdateManagedCollectorResponseBody
	GetStatus() *string
	SetValidation(v *UpdateManagedCollectorResponseBodyValidation) *UpdateManagedCollectorResponseBody
	GetValidation() *UpdateManagedCollectorResponseBodyValidation
}

type UpdateManagedCollectorResponseBody struct {
	// The identity of the managed Collector instance. This value is returned by the create operation. Use the same instance identity for query, update, and delete operations.
	//
	// example:
	//
	// mc-0123456789abcdef0123456789abcdef
	CollectorId *string `json:"collectorId,omitempty" xml:"collectorId,omitempty"`
	// The unique ID of the request, which is used to locate server-side requests and troubleshoot issues.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The instance revision number, which indicates the instance change revision accepted by the control plane. Pass the current value obtained from a query to expectedVersion when you update the instance.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
	// Instance status of the instance. Valid values: Creating, Running, Updating, Failed, Deleting, and Deleted. Instance status after an operation is accepted does not indicate that the asynchronous deployment or cleanup is complete.
	//
	// example:
	//
	// Updating
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The control plane dry run result. This parameter is returned only for dry run requests and does not start the Collector.
	Validation *UpdateManagedCollectorResponseBodyValidation `json:"validation,omitempty" xml:"validation,omitempty" type:"Struct"`
}

func (s UpdateManagedCollectorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateManagedCollectorResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateManagedCollectorResponseBody) GetCollectorId() *string {
	return s.CollectorId
}

func (s *UpdateManagedCollectorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateManagedCollectorResponseBody) GetRevision() *int64 {
	return s.Revision
}

func (s *UpdateManagedCollectorResponseBody) GetStatus() *string {
	return s.Status
}

func (s *UpdateManagedCollectorResponseBody) GetValidation() *UpdateManagedCollectorResponseBodyValidation {
	return s.Validation
}

func (s *UpdateManagedCollectorResponseBody) SetCollectorId(v string) *UpdateManagedCollectorResponseBody {
	s.CollectorId = &v
	return s
}

func (s *UpdateManagedCollectorResponseBody) SetRequestId(v string) *UpdateManagedCollectorResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateManagedCollectorResponseBody) SetRevision(v int64) *UpdateManagedCollectorResponseBody {
	s.Revision = &v
	return s
}

func (s *UpdateManagedCollectorResponseBody) SetStatus(v string) *UpdateManagedCollectorResponseBody {
	s.Status = &v
	return s
}

func (s *UpdateManagedCollectorResponseBody) SetValidation(v *UpdateManagedCollectorResponseBodyValidation) *UpdateManagedCollectorResponseBody {
	s.Validation = v
	return s
}

func (s *UpdateManagedCollectorResponseBody) Validate() error {
	if s.Validation != nil {
		if err := s.Validation.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateManagedCollectorResponseBodyValidation struct {
	// Specifies whether this change involves listener adjustments for the private network receiver protocols. Valid values:
	//
	// - true: Adjustment is required.
	//
	// - false: Adjustment is not required.
	//
	// example:
	//
	// false
	ListenersChange *bool `json:"listenersChange,omitempty" xml:"listenersChange,omitempty"`
	// Specifies whether this change involves workload replacement. Valid values:
	//
	// - true: Replacement is required.
	//
	// - false: Replacement is not required.
	//
	// example:
	//
	// true
	PodReplacement *bool `json:"podReplacement,omitempty" xml:"podReplacement,omitempty"`
	// Specifies whether the control plane dry run is passed. A value of true indicates that the dry run is passed. The dry run does not start the Collector or replace the configuration compatibility verification after the target open-source version runs.
	//
	// example:
	//
	// true
	Valid *bool `json:"valid,omitempty" xml:"valid,omitempty"`
}

func (s UpdateManagedCollectorResponseBodyValidation) String() string {
	return dara.Prettify(s)
}

func (s UpdateManagedCollectorResponseBodyValidation) GoString() string {
	return s.String()
}

func (s *UpdateManagedCollectorResponseBodyValidation) GetListenersChange() *bool {
	return s.ListenersChange
}

func (s *UpdateManagedCollectorResponseBodyValidation) GetPodReplacement() *bool {
	return s.PodReplacement
}

func (s *UpdateManagedCollectorResponseBodyValidation) GetValid() *bool {
	return s.Valid
}

func (s *UpdateManagedCollectorResponseBodyValidation) SetListenersChange(v bool) *UpdateManagedCollectorResponseBodyValidation {
	s.ListenersChange = &v
	return s
}

func (s *UpdateManagedCollectorResponseBodyValidation) SetPodReplacement(v bool) *UpdateManagedCollectorResponseBodyValidation {
	s.PodReplacement = &v
	return s
}

func (s *UpdateManagedCollectorResponseBodyValidation) SetValid(v bool) *UpdateManagedCollectorResponseBodyValidation {
	s.Valid = &v
	return s
}

func (s *UpdateManagedCollectorResponseBodyValidation) Validate() error {
	return dara.Validate(s)
}
