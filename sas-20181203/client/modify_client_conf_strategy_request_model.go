// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyClientConfStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ModifyClientConfStrategyRequest
	GetResourceDirectoryAccountId() *int64
	SetTag(v string) *ModifyClientConfStrategyRequest
	GetTag() *string
	SetTagExt(v string) *ModifyClientConfStrategyRequest
	GetTagExt() *string
	SetTagValue(v string) *ModifyClientConfStrategyRequest
	GetTagValue() *string
	SetUuid(v string) *ModifyClientConfStrategyRequest
	GetUuid() *string
	SetUuids(v []*string) *ModifyClientConfStrategyRequest
	GetUuids() []*string
}

type ModifyClientConfStrategyRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The client configuration tag.
	//
	// This parameter is required.
	//
	// example:
	//
	// machineResource
	Tag *string `json:"Tag,omitempty" xml:"Tag,omitempty"`
	// The extended tag.
	//
	// example:
	//
	// auto
	TagExt *string `json:"TagExt,omitempty" xml:"TagExt,omitempty"`
	// The client tag value. Valid values:
	//
	// - major
	//
	// - advanced
	//
	// - basic
	//
	// This parameter is required.
	//
	// example:
	//
	// advanced
	TagValue *string `json:"TagValue,omitempty" xml:"TagValue,omitempty"`
	// The UUID of the asset. You must specify either the Uuid parameter for a single asset or the Uuids parameter for multiple assets. Otherwise, the API returns a 400 error.
	//
	// example:
	//
	// 4fe8e1cd-3c37-4851-b9de-124da32c****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
	// The UUIDs of the asset instances. You can specify up to 500 UUIDs at a time. You must specify either the Uuids parameter for multiple assets or the Uuid parameter for a single asset. Otherwise, the API returns a 400 error.
	Uuids []*string `json:"Uuids,omitempty" xml:"Uuids,omitempty" type:"Repeated"`
}

func (s ModifyClientConfStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyClientConfStrategyRequest) GoString() string {
	return s.String()
}

func (s *ModifyClientConfStrategyRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyClientConfStrategyRequest) GetTag() *string {
	return s.Tag
}

func (s *ModifyClientConfStrategyRequest) GetTagExt() *string {
	return s.TagExt
}

func (s *ModifyClientConfStrategyRequest) GetTagValue() *string {
	return s.TagValue
}

func (s *ModifyClientConfStrategyRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ModifyClientConfStrategyRequest) GetUuids() []*string {
	return s.Uuids
}

func (s *ModifyClientConfStrategyRequest) SetResourceDirectoryAccountId(v int64) *ModifyClientConfStrategyRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyClientConfStrategyRequest) SetTag(v string) *ModifyClientConfStrategyRequest {
	s.Tag = &v
	return s
}

func (s *ModifyClientConfStrategyRequest) SetTagExt(v string) *ModifyClientConfStrategyRequest {
	s.TagExt = &v
	return s
}

func (s *ModifyClientConfStrategyRequest) SetTagValue(v string) *ModifyClientConfStrategyRequest {
	s.TagValue = &v
	return s
}

func (s *ModifyClientConfStrategyRequest) SetUuid(v string) *ModifyClientConfStrategyRequest {
	s.Uuid = &v
	return s
}

func (s *ModifyClientConfStrategyRequest) SetUuids(v []*string) *ModifyClientConfStrategyRequest {
	s.Uuids = v
	return s
}

func (s *ModifyClientConfStrategyRequest) Validate() error {
	return dara.Validate(s)
}
