// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserGatewaysRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *GetUserGatewaysRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *GetUserGatewaysRequest
	GetPageSize() *int32
	SetRegionId(v string) *GetUserGatewaysRequest
	GetRegionId() *string
	SetSearchKey(v string) *GetUserGatewaysRequest
	GetSearchKey() *string
}

type GetUserGatewaysRequest struct {
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 100
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region where the gateway is located.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The search keyword.
	//
	// example:
	//
	// gateway
	SearchKey *string `json:"SearchKey,omitempty" xml:"SearchKey,omitempty"`
}

func (s GetUserGatewaysRequest) String() string {
	return dara.Prettify(s)
}

func (s GetUserGatewaysRequest) GoString() string {
	return s.String()
}

func (s *GetUserGatewaysRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *GetUserGatewaysRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetUserGatewaysRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetUserGatewaysRequest) GetSearchKey() *string {
	return s.SearchKey
}

func (s *GetUserGatewaysRequest) SetPageNumber(v int32) *GetUserGatewaysRequest {
	s.PageNumber = &v
	return s
}

func (s *GetUserGatewaysRequest) SetPageSize(v int32) *GetUserGatewaysRequest {
	s.PageSize = &v
	return s
}

func (s *GetUserGatewaysRequest) SetRegionId(v string) *GetUserGatewaysRequest {
	s.RegionId = &v
	return s
}

func (s *GetUserGatewaysRequest) SetSearchKey(v string) *GetUserGatewaysRequest {
	s.SearchKey = &v
	return s
}

func (s *GetUserGatewaysRequest) Validate() error {
	return dara.Validate(s)
}
