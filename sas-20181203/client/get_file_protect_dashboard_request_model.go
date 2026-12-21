// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFileProtectDashboardRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetFileProtectDashboardRequest
	GetResourceDirectoryAccountId() *int64
}

type GetFileProtectDashboardRequest struct {
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetFileProtectDashboardRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFileProtectDashboardRequest) GoString() string {
	return s.String()
}

func (s *GetFileProtectDashboardRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetFileProtectDashboardRequest) SetResourceDirectoryAccountId(v int64) *GetFileProtectDashboardRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetFileProtectDashboardRequest) Validate() error {
	return dara.Validate(s)
}
