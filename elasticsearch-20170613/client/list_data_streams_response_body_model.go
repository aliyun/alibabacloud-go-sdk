// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataStreamsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v *ListDataStreamsResponseBodyHeaders) *ListDataStreamsResponseBody
	GetHeaders() *ListDataStreamsResponseBodyHeaders
	SetRequestId(v string) *ListDataStreamsResponseBody
	GetRequestId() *string
	SetResult(v []*ListDataStreamsResponseBodyResult) *ListDataStreamsResponseBody
	GetResult() []*ListDataStreamsResponseBodyResult
}

type ListDataStreamsResponseBody struct {
	// The response headers.
	Headers *ListDataStreamsResponseBodyHeaders `json:"Headers,omitempty" xml:"Headers,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// F99407AB-2FA9-489E-A259-40CF6DCC****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The details of the returned data streams.
	Result []*ListDataStreamsResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Repeated"`
}

func (s ListDataStreamsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDataStreamsResponseBody) GoString() string {
	return s.String()
}

func (s *ListDataStreamsResponseBody) GetHeaders() *ListDataStreamsResponseBodyHeaders {
	return s.Headers
}

func (s *ListDataStreamsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDataStreamsResponseBody) GetResult() []*ListDataStreamsResponseBodyResult {
	return s.Result
}

func (s *ListDataStreamsResponseBody) SetHeaders(v *ListDataStreamsResponseBodyHeaders) *ListDataStreamsResponseBody {
	s.Headers = v
	return s
}

func (s *ListDataStreamsResponseBody) SetRequestId(v string) *ListDataStreamsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDataStreamsResponseBody) SetResult(v []*ListDataStreamsResponseBodyResult) *ListDataStreamsResponseBody {
	s.Result = v
	return s
}

func (s *ListDataStreamsResponseBody) Validate() error {
	if s.Headers != nil {
		if err := s.Headers.Validate(); err != nil {
			return err
		}
	}
	if s.Result != nil {
		for _, item := range s.Result {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDataStreamsResponseBodyHeaders struct {
	// The total number of data streams.
	//
	// example:
	//
	// 100
	XManagedCount *int32 `json:"X-Managed-Count,omitempty" xml:"X-Managed-Count,omitempty"`
	// The total storage size of indexes. Unit: bytes.
	//
	// example:
	//
	// 143993923932990
	XManagedStorageSize *int64 `json:"X-Managed-StorageSize,omitempty" xml:"X-Managed-StorageSize,omitempty"`
}

func (s ListDataStreamsResponseBodyHeaders) String() string {
	return dara.Prettify(s)
}

func (s ListDataStreamsResponseBodyHeaders) GoString() string {
	return s.String()
}

func (s *ListDataStreamsResponseBodyHeaders) GetXManagedCount() *int32 {
	return s.XManagedCount
}

func (s *ListDataStreamsResponseBodyHeaders) GetXManagedStorageSize() *int64 {
	return s.XManagedStorageSize
}

func (s *ListDataStreamsResponseBodyHeaders) SetXManagedCount(v int32) *ListDataStreamsResponseBodyHeaders {
	s.XManagedCount = &v
	return s
}

func (s *ListDataStreamsResponseBodyHeaders) SetXManagedStorageSize(v int64) *ListDataStreamsResponseBodyHeaders {
	s.XManagedStorageSize = &v
	return s
}

func (s *ListDataStreamsResponseBodyHeaders) Validate() error {
	return dara.Validate(s)
}

type ListDataStreamsResponseBodyResult struct {
	// The health status of the data stream. Valid values:
	//
	// - Green: Healthy.
	//
	// - Yellow: Warning.
	//
	// - Red: Error.
	//
	// example:
	//
	// Green
	Health *string `json:"health,omitempty" xml:"health,omitempty"`
	// The name of the lifecycle policy.
	//
	// example:
	//
	// rollver1
	IlmPolicyName *string `json:"ilmPolicyName,omitempty" xml:"ilmPolicyName,omitempty"`
	// The name of the index template.
	//
	// example:
	//
	// template1
	IndexTemplateName *string `json:"indexTemplateName,omitempty" xml:"indexTemplateName,omitempty"`
	// The information about the indexes in the current data stream.
	Indices []*ListDataStreamsResponseBodyResultIndices `json:"indices,omitempty" xml:"indices,omitempty" type:"Repeated"`
	// The total storage space occupied by managed indexes in the current data stream. Unit: bytes.
	//
	// example:
	//
	// 1788239393298
	ManagedStorageSize *int64 `json:"managedStorageSize,omitempty" xml:"managedStorageSize,omitempty"`
	// The name of the index.
	//
	// example:
	//
	// my-index-0001
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The total storage space occupied by all indexes in the current data stream. Unit: bytes.
	//
	// example:
	//
	// 1788239393298
	TotalStorageSize *int64 `json:"totalStorageSize,omitempty" xml:"totalStorageSize,omitempty"`
}

func (s ListDataStreamsResponseBodyResult) String() string {
	return dara.Prettify(s)
}

func (s ListDataStreamsResponseBodyResult) GoString() string {
	return s.String()
}

func (s *ListDataStreamsResponseBodyResult) GetHealth() *string {
	return s.Health
}

func (s *ListDataStreamsResponseBodyResult) GetIlmPolicyName() *string {
	return s.IlmPolicyName
}

func (s *ListDataStreamsResponseBodyResult) GetIndexTemplateName() *string {
	return s.IndexTemplateName
}

func (s *ListDataStreamsResponseBodyResult) GetIndices() []*ListDataStreamsResponseBodyResultIndices {
	return s.Indices
}

func (s *ListDataStreamsResponseBodyResult) GetManagedStorageSize() *int64 {
	return s.ManagedStorageSize
}

func (s *ListDataStreamsResponseBodyResult) GetName() *string {
	return s.Name
}

func (s *ListDataStreamsResponseBodyResult) GetTotalStorageSize() *int64 {
	return s.TotalStorageSize
}

func (s *ListDataStreamsResponseBodyResult) SetHealth(v string) *ListDataStreamsResponseBodyResult {
	s.Health = &v
	return s
}

func (s *ListDataStreamsResponseBodyResult) SetIlmPolicyName(v string) *ListDataStreamsResponseBodyResult {
	s.IlmPolicyName = &v
	return s
}

func (s *ListDataStreamsResponseBodyResult) SetIndexTemplateName(v string) *ListDataStreamsResponseBodyResult {
	s.IndexTemplateName = &v
	return s
}

func (s *ListDataStreamsResponseBodyResult) SetIndices(v []*ListDataStreamsResponseBodyResultIndices) *ListDataStreamsResponseBodyResult {
	s.Indices = v
	return s
}

func (s *ListDataStreamsResponseBodyResult) SetManagedStorageSize(v int64) *ListDataStreamsResponseBodyResult {
	s.ManagedStorageSize = &v
	return s
}

func (s *ListDataStreamsResponseBodyResult) SetName(v string) *ListDataStreamsResponseBodyResult {
	s.Name = &v
	return s
}

func (s *ListDataStreamsResponseBodyResult) SetTotalStorageSize(v int64) *ListDataStreamsResponseBodyResult {
	s.TotalStorageSize = &v
	return s
}

func (s *ListDataStreamsResponseBodyResult) Validate() error {
	if s.Indices != nil {
		for _, item := range s.Indices {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDataStreamsResponseBodyResultIndices struct {
	// The time when the data stream list was queried.
	//
	// example:
	//
	// 2018-07-13T03:58:07.253Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The health status of the index. Valid values:
	//
	// - Green: Healthy.
	//
	// - Yellow: Warning.
	//
	// - Red: Error.
	//
	// example:
	//
	// Green
	Health *string `json:"health,omitempty" xml:"health,omitempty"`
	// **[Deprecated]*	- This field is deprecated and can be ignored.
	//
	// example:
	//
	// false
	IsManaged *bool `json:"isManaged,omitempty" xml:"isManaged,omitempty"`
	// The managed status of the index. Valid values:
	//
	// - following: Managed.
	//
	// - closing: Being unmanaged.
	//
	// - closed: Not managed.
	//
	// example:
	//
	// following
	ManagedStatus *string `json:"managedStatus,omitempty" xml:"managedStatus,omitempty"`
	// The name of the data stream.
	//
	// example:
	//
	// Log1
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The total storage space occupied by the current index. Unit: bytes.
	//
	// example:
	//
	// 15393899
	Size *int64 `json:"size,omitempty" xml:"size,omitempty"`
}

func (s ListDataStreamsResponseBodyResultIndices) String() string {
	return dara.Prettify(s)
}

func (s ListDataStreamsResponseBodyResultIndices) GoString() string {
	return s.String()
}

func (s *ListDataStreamsResponseBodyResultIndices) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListDataStreamsResponseBodyResultIndices) GetHealth() *string {
	return s.Health
}

func (s *ListDataStreamsResponseBodyResultIndices) GetIsManaged() *bool {
	return s.IsManaged
}

func (s *ListDataStreamsResponseBodyResultIndices) GetManagedStatus() *string {
	return s.ManagedStatus
}

func (s *ListDataStreamsResponseBodyResultIndices) GetName() *string {
	return s.Name
}

func (s *ListDataStreamsResponseBodyResultIndices) GetSize() *int64 {
	return s.Size
}

func (s *ListDataStreamsResponseBodyResultIndices) SetCreateTime(v string) *ListDataStreamsResponseBodyResultIndices {
	s.CreateTime = &v
	return s
}

func (s *ListDataStreamsResponseBodyResultIndices) SetHealth(v string) *ListDataStreamsResponseBodyResultIndices {
	s.Health = &v
	return s
}

func (s *ListDataStreamsResponseBodyResultIndices) SetIsManaged(v bool) *ListDataStreamsResponseBodyResultIndices {
	s.IsManaged = &v
	return s
}

func (s *ListDataStreamsResponseBodyResultIndices) SetManagedStatus(v string) *ListDataStreamsResponseBodyResultIndices {
	s.ManagedStatus = &v
	return s
}

func (s *ListDataStreamsResponseBodyResultIndices) SetName(v string) *ListDataStreamsResponseBodyResultIndices {
	s.Name = &v
	return s
}

func (s *ListDataStreamsResponseBodyResultIndices) SetSize(v int64) *ListDataStreamsResponseBodyResultIndices {
	s.Size = &v
	return s
}

func (s *ListDataStreamsResponseBodyResultIndices) Validate() error {
	return dara.Validate(s)
}
