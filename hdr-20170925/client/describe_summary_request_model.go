// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityToken(v string) *DescribeSummaryRequest
	GetSecurityToken() *string
}

type DescribeSummaryRequest struct {
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSummaryRequest) GoString() string {
	return s.String()
}

func (s *DescribeSummaryRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeSummaryRequest) SetSecurityToken(v string) *DescribeSummaryRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeSummaryRequest) Validate() error {
	return dara.Validate(s)
}
