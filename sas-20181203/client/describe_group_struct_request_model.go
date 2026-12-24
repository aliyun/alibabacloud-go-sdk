// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGroupStructRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeGroupStructRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeGroupStructRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeGroupStructRequest struct {
	// The language type for the request and response messages. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang                       *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeGroupStructRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGroupStructRequest) GoString() string {
	return s.String()
}

func (s *DescribeGroupStructRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeGroupStructRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeGroupStructRequest) SetLang(v string) *DescribeGroupStructRequest {
	s.Lang = &v
	return s
}

func (s *DescribeGroupStructRequest) SetResourceDirectoryAccountId(v int64) *DescribeGroupStructRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeGroupStructRequest) Validate() error {
	return dara.Validate(s)
}
