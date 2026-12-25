// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAegisForLingjunStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListAegisForLingjunStatusRequest
	GetResourceDirectoryAccountId() *int64
	SetUuids(v []*string) *ListAegisForLingjunStatusRequest
	GetUuids() []*string
}

type ListAegisForLingjunStatusRequest struct {
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of UUIDs that uniquely identify Lingjun bare metal instances.
	//
	// This parameter is required. If this parameter is not provided, the service returns an HTTP 400 fault with the error message "illegal parameter, param is uuids".
	Uuids []*string `json:"Uuids,omitempty" xml:"Uuids,omitempty" type:"Repeated"`
}

func (s ListAegisForLingjunStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAegisForLingjunStatusRequest) GoString() string {
	return s.String()
}

func (s *ListAegisForLingjunStatusRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListAegisForLingjunStatusRequest) GetUuids() []*string {
	return s.Uuids
}

func (s *ListAegisForLingjunStatusRequest) SetResourceDirectoryAccountId(v int64) *ListAegisForLingjunStatusRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListAegisForLingjunStatusRequest) SetUuids(v []*string) *ListAegisForLingjunStatusRequest {
	s.Uuids = v
	return s
}

func (s *ListAegisForLingjunStatusRequest) Validate() error {
	return dara.Validate(s)
}
