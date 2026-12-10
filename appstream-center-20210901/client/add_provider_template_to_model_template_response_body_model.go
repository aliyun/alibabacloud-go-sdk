// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddProviderTemplateToModelTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *AddProviderTemplateToModelTemplateResponseBody
	GetRequestId() *string
}

type AddProviderTemplateToModelTemplateResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s AddProviderTemplateToModelTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddProviderTemplateToModelTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *AddProviderTemplateToModelTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddProviderTemplateToModelTemplateResponseBody) SetRequestId(v string) *AddProviderTemplateToModelTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddProviderTemplateToModelTemplateResponseBody) Validate() error {
	return dara.Validate(s)
}
