// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateManagedCollectorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCollectorId(v string) *CreateManagedCollectorResponseBody
	GetCollectorId() *string
	SetRequestId(v string) *CreateManagedCollectorResponseBody
	GetRequestId() *string
	SetRevision(v int64) *CreateManagedCollectorResponseBody
	GetRevision() *int64
	SetStatus(v string) *CreateManagedCollectorResponseBody
	GetStatus() *string
	SetValidation(v *CreateManagedCollectorResponseBodyValidation) *CreateManagedCollectorResponseBody
	GetValidation() *CreateManagedCollectorResponseBodyValidation
}

type CreateManagedCollectorResponseBody struct {
	// The instance identity of the managed Collector. This value is returned by the create operation. Use the same instance identity for query, update, and delete operations.
	//
	// example:
	//
	// mc-0123456789abcdef0123456789abcdef
	CollectorId *string `json:"collectorId,omitempty" xml:"collectorId,omitempty"`
	// The unique identifier of the request. This ID is used to locate server-side requests and troubleshoot issues.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The revision number of the instance, which indicates the instance change revision accepted by the control plane. When you update the instance, pass the current value obtained from the query operation to expectedVersion.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
	// Instance status of the instance. Valid values: Creating, Running, Updating, Failed, Deleting, and Deleted. Instance status after an operation is accepted does not indicate that the asynchronous deployment or cleanup is complete.
	//
	// example:
	//
	// Creating
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The control plane dry run result. This parameter is returned only for dry run requests and does not start the Collector.
	Validation *CreateManagedCollectorResponseBodyValidation `json:"validation,omitempty" xml:"validation,omitempty" type:"Struct"`
}

func (s CreateManagedCollectorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedCollectorResponseBody) GoString() string {
	return s.String()
}

func (s *CreateManagedCollectorResponseBody) GetCollectorId() *string {
	return s.CollectorId
}

func (s *CreateManagedCollectorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateManagedCollectorResponseBody) GetRevision() *int64 {
	return s.Revision
}

func (s *CreateManagedCollectorResponseBody) GetStatus() *string {
	return s.Status
}

func (s *CreateManagedCollectorResponseBody) GetValidation() *CreateManagedCollectorResponseBodyValidation {
	return s.Validation
}

func (s *CreateManagedCollectorResponseBody) SetCollectorId(v string) *CreateManagedCollectorResponseBody {
	s.CollectorId = &v
	return s
}

func (s *CreateManagedCollectorResponseBody) SetRequestId(v string) *CreateManagedCollectorResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateManagedCollectorResponseBody) SetRevision(v int64) *CreateManagedCollectorResponseBody {
	s.Revision = &v
	return s
}

func (s *CreateManagedCollectorResponseBody) SetStatus(v string) *CreateManagedCollectorResponseBody {
	s.Status = &v
	return s
}

func (s *CreateManagedCollectorResponseBody) SetValidation(v *CreateManagedCollectorResponseBodyValidation) *CreateManagedCollectorResponseBody {
	s.Validation = v
	return s
}

func (s *CreateManagedCollectorResponseBody) Validate() error {
	if s.Validation != nil {
		if err := s.Validation.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedCollectorResponseBodyValidation struct {
	// Indicates whether this change involves listener adjustments for the private network receiver protocols. Valid values:
	//
	// - true: Adjustment is required.
	//
	// - false: Adjustment is not required.
	//
	// example:
	//
	// false
	ListenersChange *bool `json:"listenersChange,omitempty" xml:"listenersChange,omitempty"`
	// Indicates whether this change involves workload replacement. Valid values:
	//
	// - true: Replacement is required.
	//
	// - false: Replacement is not required.
	//
	// example:
	//
	// true
	PodReplacement *bool `json:"podReplacement,omitempty" xml:"podReplacement,omitempty"`
	// Indicates whether the control plane dry run is passed. A value of true indicates that the dry run is passed. The dry run does not start the Collector and does not replace the configuration compatibility verification after the target open source version is run.
	//
	// example:
	//
	// true
	Valid *bool `json:"valid,omitempty" xml:"valid,omitempty"`
}

func (s CreateManagedCollectorResponseBodyValidation) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedCollectorResponseBodyValidation) GoString() string {
	return s.String()
}

func (s *CreateManagedCollectorResponseBodyValidation) GetListenersChange() *bool {
	return s.ListenersChange
}

func (s *CreateManagedCollectorResponseBodyValidation) GetPodReplacement() *bool {
	return s.PodReplacement
}

func (s *CreateManagedCollectorResponseBodyValidation) GetValid() *bool {
	return s.Valid
}

func (s *CreateManagedCollectorResponseBodyValidation) SetListenersChange(v bool) *CreateManagedCollectorResponseBodyValidation {
	s.ListenersChange = &v
	return s
}

func (s *CreateManagedCollectorResponseBodyValidation) SetPodReplacement(v bool) *CreateManagedCollectorResponseBodyValidation {
	s.PodReplacement = &v
	return s
}

func (s *CreateManagedCollectorResponseBodyValidation) SetValid(v bool) *CreateManagedCollectorResponseBodyValidation {
	s.Valid = &v
	return s
}

func (s *CreateManagedCollectorResponseBodyValidation) Validate() error {
	return dara.Validate(s)
}
