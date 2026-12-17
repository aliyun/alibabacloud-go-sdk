// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeOperateInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeOperateInfoRequest
	GetLang() *string
	SetSourceIp(v string) *DescribeOperateInfoRequest
	GetSourceIp() *string
}

type DescribeOperateInfoRequest struct {
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The source IP address of the request. You do not need to specify this parameter because the system automatically retrieves the value.
	//
	// example:
	//
	// 1.2.XXX.XXX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeOperateInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeOperateInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeOperateInfoRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeOperateInfoRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeOperateInfoRequest) SetLang(v string) *DescribeOperateInfoRequest {
	s.Lang = &v
	return s
}

func (s *DescribeOperateInfoRequest) SetSourceIp(v string) *DescribeOperateInfoRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeOperateInfoRequest) Validate() error {
	return dara.Validate(s)
}
