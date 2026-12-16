// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAutoFixConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfigId(v string) *DescribeAutoFixConfigRequest
	GetConfigId() *string
	SetLang(v string) *DescribeAutoFixConfigRequest
	GetLang() *string
}

type DescribeAutoFixConfigRequest struct {
	// The ID of the automatic fix configuration.
	//
	// example:
	//
	// 12345
	ConfigId *string `json:"ConfigId,omitempty" xml:"ConfigId,omitempty"`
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
}

func (s DescribeAutoFixConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAutoFixConfigRequest) GoString() string {
	return s.String()
}

func (s *DescribeAutoFixConfigRequest) GetConfigId() *string {
	return s.ConfigId
}

func (s *DescribeAutoFixConfigRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeAutoFixConfigRequest) SetConfigId(v string) *DescribeAutoFixConfigRequest {
	s.ConfigId = &v
	return s
}

func (s *DescribeAutoFixConfigRequest) SetLang(v string) *DescribeAutoFixConfigRequest {
	s.Lang = &v
	return s
}

func (s *DescribeAutoFixConfigRequest) Validate() error {
	return dara.Validate(s)
}
