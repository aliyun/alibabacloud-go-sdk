// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetQuotaApplicationProgressInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApplicationId(v string) *GetQuotaApplicationProgressInfoRequest
	GetApplicationId() *string
}

type GetQuotaApplicationProgressInfoRequest struct {
	// example:
	//
	// d314d6ae-867d-484c-9009-3d421a80****
	ApplicationId *string `json:"ApplicationId,omitempty" xml:"ApplicationId,omitempty"`
}

func (s GetQuotaApplicationProgressInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaApplicationProgressInfoRequest) GoString() string {
	return s.String()
}

func (s *GetQuotaApplicationProgressInfoRequest) GetApplicationId() *string {
	return s.ApplicationId
}

func (s *GetQuotaApplicationProgressInfoRequest) SetApplicationId(v string) *GetQuotaApplicationProgressInfoRequest {
	s.ApplicationId = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoRequest) Validate() error {
	return dara.Validate(s)
}
