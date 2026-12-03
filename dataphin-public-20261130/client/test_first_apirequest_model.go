// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestFirstAPIRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *TestFirstAPIRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *TestFirstAPIRequest
	GetOpUserId() *string
}

type TestFirstAPIRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
}

func (s TestFirstAPIRequest) String() string {
	return dara.Prettify(s)
}

func (s TestFirstAPIRequest) GoString() string {
	return s.String()
}

func (s *TestFirstAPIRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *TestFirstAPIRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *TestFirstAPIRequest) SetOpTenantId(v int64) *TestFirstAPIRequest {
	s.OpTenantId = &v
	return s
}

func (s *TestFirstAPIRequest) SetOpUserId(v string) *TestFirstAPIRequest {
	s.OpUserId = &v
	return s
}

func (s *TestFirstAPIRequest) Validate() error {
	return dara.Validate(s)
}
