// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAegisForLingjunStatusShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListAegisForLingjunStatusShrinkRequest
	GetResourceDirectoryAccountId() *int64
	SetUuidsShrink(v string) *ListAegisForLingjunStatusShrinkRequest
	GetUuidsShrink() *string
}

type ListAegisForLingjunStatusShrinkRequest struct {
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of universally unique identifiers (UUIDs) of Lingjun bare metal instances. This parameter is required. If this parameter is not specified, the service returns HTTP 400 with the error message: illegal parameter, param is uuids.
	UuidsShrink *string `json:"Uuids,omitempty" xml:"Uuids,omitempty"`
}

func (s ListAegisForLingjunStatusShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAegisForLingjunStatusShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListAegisForLingjunStatusShrinkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListAegisForLingjunStatusShrinkRequest) GetUuidsShrink() *string {
	return s.UuidsShrink
}

func (s *ListAegisForLingjunStatusShrinkRequest) SetResourceDirectoryAccountId(v int64) *ListAegisForLingjunStatusShrinkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListAegisForLingjunStatusShrinkRequest) SetUuidsShrink(v string) *ListAegisForLingjunStatusShrinkRequest {
	s.UuidsShrink = &v
	return s
}

func (s *ListAegisForLingjunStatusShrinkRequest) Validate() error {
	return dara.Validate(s)
}
