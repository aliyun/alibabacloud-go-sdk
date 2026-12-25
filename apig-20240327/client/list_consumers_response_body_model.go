// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListConsumersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListConsumersResponseBody
	GetCode() *string
	SetData(v *ListConsumersResponseBodyData) *ListConsumersResponseBody
	GetData() *ListConsumersResponseBodyData
	SetMessage(v string) *ListConsumersResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListConsumersResponseBody
	GetRequestId() *string
}

type ListConsumersResponseBody struct {
	// The response code.
	//
	// example:
	//
	// Ok
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The response data.
	Data *ListConsumersResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 9BDD6A7C-CBA7-504F-B8C5-51B9F16590F7
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListConsumersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListConsumersResponseBody) GoString() string {
	return s.String()
}

func (s *ListConsumersResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListConsumersResponseBody) GetData() *ListConsumersResponseBodyData {
	return s.Data
}

func (s *ListConsumersResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListConsumersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListConsumersResponseBody) SetCode(v string) *ListConsumersResponseBody {
	s.Code = &v
	return s
}

func (s *ListConsumersResponseBody) SetData(v *ListConsumersResponseBodyData) *ListConsumersResponseBody {
	s.Data = v
	return s
}

func (s *ListConsumersResponseBody) SetMessage(v string) *ListConsumersResponseBody {
	s.Message = &v
	return s
}

func (s *ListConsumersResponseBody) SetRequestId(v string) *ListConsumersResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListConsumersResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListConsumersResponseBodyData struct {
	// The count of expiration reminders for all consumers under the same account and gateway type. This count is not affected by the name, description, status filters, or pagination. This field is returned only when includeExpirationSummary is set to true.
	ExpirationSummary *ListConsumersResponseBodyDataExpirationSummary `json:"expirationSummary,omitempty" xml:"expirationSummary,omitempty" type:"Struct"`
	// The list of consumers.
	Items []*ListConsumersResponseBodyDataItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 18
	TotalSize *int32 `json:"totalSize,omitempty" xml:"totalSize,omitempty"`
}

func (s ListConsumersResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListConsumersResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListConsumersResponseBodyData) GetExpirationSummary() *ListConsumersResponseBodyDataExpirationSummary {
	return s.ExpirationSummary
}

func (s *ListConsumersResponseBodyData) GetItems() []*ListConsumersResponseBodyDataItems {
	return s.Items
}

func (s *ListConsumersResponseBodyData) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListConsumersResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListConsumersResponseBodyData) GetTotalSize() *int32 {
	return s.TotalSize
}

func (s *ListConsumersResponseBodyData) SetExpirationSummary(v *ListConsumersResponseBodyDataExpirationSummary) *ListConsumersResponseBodyData {
	s.ExpirationSummary = v
	return s
}

func (s *ListConsumersResponseBodyData) SetItems(v []*ListConsumersResponseBodyDataItems) *ListConsumersResponseBodyData {
	s.Items = v
	return s
}

func (s *ListConsumersResponseBodyData) SetPageNumber(v int32) *ListConsumersResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListConsumersResponseBodyData) SetPageSize(v int32) *ListConsumersResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListConsumersResponseBodyData) SetTotalSize(v int32) *ListConsumersResponseBodyData {
	s.TotalSize = &v
	return s
}

func (s *ListConsumersResponseBodyData) Validate() error {
	if s.ExpirationSummary != nil {
		if err := s.ExpirationSummary.Validate(); err != nil {
			return err
		}
	}
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListConsumersResponseBodyDataExpirationSummary struct {
	// The number of unexpired consumers with a remaining validity period of no more than seven days, including those that are manually disabled.
	//
	// example:
	//
	// 1
	AboutToExpire *int64 `json:"aboutToExpire,omitempty" xml:"aboutToExpire,omitempty"`
	// The number of expired consumers, including those that are manually disabled.
	//
	// example:
	//
	// 2
	Expired *int64 `json:"expired,omitempty" xml:"expired,omitempty"`
}

func (s ListConsumersResponseBodyDataExpirationSummary) String() string {
	return dara.Prettify(s)
}

func (s ListConsumersResponseBodyDataExpirationSummary) GoString() string {
	return s.String()
}

func (s *ListConsumersResponseBodyDataExpirationSummary) GetAboutToExpire() *int64 {
	return s.AboutToExpire
}

func (s *ListConsumersResponseBodyDataExpirationSummary) GetExpired() *int64 {
	return s.Expired
}

func (s *ListConsumersResponseBodyDataExpirationSummary) SetAboutToExpire(v int64) *ListConsumersResponseBodyDataExpirationSummary {
	s.AboutToExpire = &v
	return s
}

func (s *ListConsumersResponseBodyDataExpirationSummary) SetExpired(v int64) *ListConsumersResponseBodyDataExpirationSummary {
	s.Expired = &v
	return s
}

func (s *ListConsumersResponseBodyDataExpirationSummary) Validate() error {
	return dara.Validate(s)
}

type ListConsumersResponseBodyDataItems struct {
	// The consumer ID.
	//
	// example:
	//
	// cs-csheiftlhtgmp0j0hp4g
	ConsumerId *string `json:"consumerId,omitempty" xml:"consumerId,omitempty"`
	// The creation timestamp.
	//
	// example:
	//
	// 1721097861050
	CreateTimestamp *int64 `json:"createTimestamp,omitempty" xml:"createTimestamp,omitempty"`
	// The publish status of the API in the current environment.
	//
	// example:
	//
	// {}
	DeployStatus *string `json:"deployStatus,omitempty" xml:"deployStatus,omitempty"`
	// The description.
	//
	// example:
	//
	// Test consumer
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Specifies whether the consumer is enabled.
	//
	// example:
	//
	// true
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The expiration time of the consumer. The value is a UNIX timestamp in seconds in UTC. A null value indicates that the consumer is permanently valid.
	//
	// example:
	//
	// 1893456000
	ExpireAt *int64 `json:"expireAt,omitempty" xml:"expireAt,omitempty"`
	// The expiration status. Valid values: Permanent, InEffect, AboutToExpire, and Expired. The status is accurate to the second. A remaining validity period of exactly seven days is considered AboutToExpire, and an expired period is considered Expired.
	//
	// example:
	//
	// InEffect
	ExpireStatus *string `json:"expireStatus,omitempty" xml:"expireStatus,omitempty"`
	// The saved extended information of the consumer.
	//
	// example:
	//
	// partner-a
	ExtInfo *string `json:"extInfo,omitempty" xml:"extInfo,omitempty"`
	// The consumer name.
	//
	// example:
	//
	// user-service
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The update timestamp.
	//
	// example:
	//
	// 1721123855214
	UpdateTimestamp *int64 `json:"updateTimestamp,omitempty" xml:"updateTimestamp,omitempty"`
}

func (s ListConsumersResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListConsumersResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListConsumersResponseBodyDataItems) GetConsumerId() *string {
	return s.ConsumerId
}

func (s *ListConsumersResponseBodyDataItems) GetCreateTimestamp() *int64 {
	return s.CreateTimestamp
}

func (s *ListConsumersResponseBodyDataItems) GetDeployStatus() *string {
	return s.DeployStatus
}

func (s *ListConsumersResponseBodyDataItems) GetDescription() *string {
	return s.Description
}

func (s *ListConsumersResponseBodyDataItems) GetEnable() *bool {
	return s.Enable
}

func (s *ListConsumersResponseBodyDataItems) GetExpireAt() *int64 {
	return s.ExpireAt
}

func (s *ListConsumersResponseBodyDataItems) GetExpireStatus() *string {
	return s.ExpireStatus
}

func (s *ListConsumersResponseBodyDataItems) GetExtInfo() *string {
	return s.ExtInfo
}

func (s *ListConsumersResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListConsumersResponseBodyDataItems) GetUpdateTimestamp() *int64 {
	return s.UpdateTimestamp
}

func (s *ListConsumersResponseBodyDataItems) SetConsumerId(v string) *ListConsumersResponseBodyDataItems {
	s.ConsumerId = &v
	return s
}

func (s *ListConsumersResponseBodyDataItems) SetCreateTimestamp(v int64) *ListConsumersResponseBodyDataItems {
	s.CreateTimestamp = &v
	return s
}

func (s *ListConsumersResponseBodyDataItems) SetDeployStatus(v string) *ListConsumersResponseBodyDataItems {
	s.DeployStatus = &v
	return s
}

func (s *ListConsumersResponseBodyDataItems) SetDescription(v string) *ListConsumersResponseBodyDataItems {
	s.Description = &v
	return s
}

func (s *ListConsumersResponseBodyDataItems) SetEnable(v bool) *ListConsumersResponseBodyDataItems {
	s.Enable = &v
	return s
}

func (s *ListConsumersResponseBodyDataItems) SetExpireAt(v int64) *ListConsumersResponseBodyDataItems {
	s.ExpireAt = &v
	return s
}

func (s *ListConsumersResponseBodyDataItems) SetExpireStatus(v string) *ListConsumersResponseBodyDataItems {
	s.ExpireStatus = &v
	return s
}

func (s *ListConsumersResponseBodyDataItems) SetExtInfo(v string) *ListConsumersResponseBodyDataItems {
	s.ExtInfo = &v
	return s
}

func (s *ListConsumersResponseBodyDataItems) SetName(v string) *ListConsumersResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListConsumersResponseBodyDataItems) SetUpdateTimestamp(v int64) *ListConsumersResponseBodyDataItems {
	s.UpdateTimestamp = &v
	return s
}

func (s *ListConsumersResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
