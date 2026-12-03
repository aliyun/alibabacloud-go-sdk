// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetProgressRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNum(v int32) *GetProgressRequest
	GetPageNum() *int32
	SetPageSize(v int32) *GetProgressRequest
	GetPageSize() *int32
}

type GetProgressRequest struct {
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNum *int32 `json:"pageNum,omitempty" xml:"pageNum,omitempty"`
	// The number of data sources to return on each page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
}

func (s GetProgressRequest) String() string {
	return dara.Prettify(s)
}

func (s GetProgressRequest) GoString() string {
	return s.String()
}

func (s *GetProgressRequest) GetPageNum() *int32 {
	return s.PageNum
}

func (s *GetProgressRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetProgressRequest) SetPageNum(v int32) *GetProgressRequest {
	s.PageNum = &v
	return s
}

func (s *GetProgressRequest) SetPageSize(v int32) *GetProgressRequest {
	s.PageSize = &v
	return s
}

func (s *GetProgressRequest) Validate() error {
	return dara.Validate(s)
}
