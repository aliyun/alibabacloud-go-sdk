// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUserClawInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClawId(v string) *ListUserClawInstanceRequest
	GetClawId() *string
	SetCurrentPage(v int32) *ListUserClawInstanceRequest
	GetCurrentPage() *int32
	SetLang(v string) *ListUserClawInstanceRequest
	GetLang() *string
	SetPageSize(v int32) *ListUserClawInstanceRequest
	GetPageSize() *int32
	SetSourceIp(v string) *ListUserClawInstanceRequest
	GetSourceIp() *string
}

type ListUserClawInstanceRequest struct {
	// The instance ID for exact filtering. If you do not specify this parameter, all matched instances are returned.
	//
	// example:
	//
	// b7e2f9a4c1d84e6f9a0b3c5d7e8f1a2b
	ClawId *string `json:"ClawId,omitempty" xml:"ClawId,omitempty"`
	// The page number. Default value: 1. Note: The server currently only echoes this value and does not actually paginate the list.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// A reserved parameter. The current version of the server does not use this parameter. Specifying this parameter does not take effect.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The number of entries to return on each page. Default value: 20. Note: The server currently only echoes this value and does not actually paginate the list. All matched instances are returned.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The source IP address of the request. You do not need to specify this parameter. The system automatically retrieves it.
	//
	// example:
	//
	// 1.2.XXX.XXX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s ListUserClawInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUserClawInstanceRequest) GoString() string {
	return s.String()
}

func (s *ListUserClawInstanceRequest) GetClawId() *string {
	return s.ClawId
}

func (s *ListUserClawInstanceRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListUserClawInstanceRequest) GetLang() *string {
	return s.Lang
}

func (s *ListUserClawInstanceRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListUserClawInstanceRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *ListUserClawInstanceRequest) SetClawId(v string) *ListUserClawInstanceRequest {
	s.ClawId = &v
	return s
}

func (s *ListUserClawInstanceRequest) SetCurrentPage(v int32) *ListUserClawInstanceRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListUserClawInstanceRequest) SetLang(v string) *ListUserClawInstanceRequest {
	s.Lang = &v
	return s
}

func (s *ListUserClawInstanceRequest) SetPageSize(v int32) *ListUserClawInstanceRequest {
	s.PageSize = &v
	return s
}

func (s *ListUserClawInstanceRequest) SetSourceIp(v string) *ListUserClawInstanceRequest {
	s.SourceIp = &v
	return s
}

func (s *ListUserClawInstanceRequest) Validate() error {
	return dara.Validate(s)
}
