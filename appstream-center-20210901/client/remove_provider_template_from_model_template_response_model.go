// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveProviderTemplateFromModelTemplateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveProviderTemplateFromModelTemplateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveProviderTemplateFromModelTemplateResponse
	GetStatusCode() *int32
	SetBody(v *RemoveProviderTemplateFromModelTemplateResponseBody) *RemoveProviderTemplateFromModelTemplateResponse
	GetBody() *RemoveProviderTemplateFromModelTemplateResponseBody
}

type RemoveProviderTemplateFromModelTemplateResponse struct {
	Headers    map[string]*string                                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveProviderTemplateFromModelTemplateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveProviderTemplateFromModelTemplateResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveProviderTemplateFromModelTemplateResponse) GoString() string {
	return s.String()
}

func (s *RemoveProviderTemplateFromModelTemplateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveProviderTemplateFromModelTemplateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveProviderTemplateFromModelTemplateResponse) GetBody() *RemoveProviderTemplateFromModelTemplateResponseBody {
	return s.Body
}

func (s *RemoveProviderTemplateFromModelTemplateResponse) SetHeaders(v map[string]*string) *RemoveProviderTemplateFromModelTemplateResponse {
	s.Headers = v
	return s
}

func (s *RemoveProviderTemplateFromModelTemplateResponse) SetStatusCode(v int32) *RemoveProviderTemplateFromModelTemplateResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveProviderTemplateFromModelTemplateResponse) SetBody(v *RemoveProviderTemplateFromModelTemplateResponseBody) *RemoveProviderTemplateFromModelTemplateResponse {
	s.Body = v
	return s
}

func (s *RemoveProviderTemplateFromModelTemplateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
