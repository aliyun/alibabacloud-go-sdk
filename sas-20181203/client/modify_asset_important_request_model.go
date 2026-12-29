// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAssetImportantRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImportantCode(v int32) *ModifyAssetImportantRequest
	GetImportantCode() *int32
	SetResourceDirectoryAccountId(v int64) *ModifyAssetImportantRequest
	GetResourceDirectoryAccountId() *int64
	SetUuidList(v string) *ModifyAssetImportantRequest
	GetUuidList() *string
}

type ModifyAssetImportantRequest struct {
	// The importance level. Valid values:
	//
	// - **0**: Test.
	//
	// - **1**: Normal.
	//
	// - **2**: Important.
	//
	// example:
	//
	// 0
	ImportantCode              *int32 `json:"ImportantCode,omitempty" xml:"ImportantCode,omitempty"`
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of server UUIDs. Separate multiple UUIDs with commas (,).
	//
	// > You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain this parameter.
	//
	// example:
	//
	// 076a446d-df7d-424c-bdc5-bb5dc7f1****
	UuidList *string `json:"UuidList,omitempty" xml:"UuidList,omitempty"`
}

func (s ModifyAssetImportantRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyAssetImportantRequest) GoString() string {
	return s.String()
}

func (s *ModifyAssetImportantRequest) GetImportantCode() *int32 {
	return s.ImportantCode
}

func (s *ModifyAssetImportantRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyAssetImportantRequest) GetUuidList() *string {
	return s.UuidList
}

func (s *ModifyAssetImportantRequest) SetImportantCode(v int32) *ModifyAssetImportantRequest {
	s.ImportantCode = &v
	return s
}

func (s *ModifyAssetImportantRequest) SetResourceDirectoryAccountId(v int64) *ModifyAssetImportantRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyAssetImportantRequest) SetUuidList(v string) *ModifyAssetImportantRequest {
	s.UuidList = &v
	return s
}

func (s *ModifyAssetImportantRequest) Validate() error {
	return dara.Validate(s)
}
