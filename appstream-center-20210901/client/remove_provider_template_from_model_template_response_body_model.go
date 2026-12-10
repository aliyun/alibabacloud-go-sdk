// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveProviderTemplateFromModelTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *RemoveProviderTemplateFromModelTemplateResponseBody
	GetRequestId() *string
}

type RemoveProviderTemplateFromModelTemplateResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s RemoveProviderTemplateFromModelTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveProviderTemplateFromModelTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveProviderTemplateFromModelTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveProviderTemplateFromModelTemplateResponseBody) SetRequestId(v string) *RemoveProviderTemplateFromModelTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveProviderTemplateFromModelTemplateResponseBody) Validate() error {
	return dara.Validate(s)
}
