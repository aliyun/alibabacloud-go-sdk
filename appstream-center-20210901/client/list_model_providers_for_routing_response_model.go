// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListModelProvidersForRoutingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListModelProvidersForRoutingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListModelProvidersForRoutingResponse
	GetStatusCode() *int32
	SetBody(v *ListModelProvidersForRoutingResponseBody) *ListModelProvidersForRoutingResponse
	GetBody() *ListModelProvidersForRoutingResponseBody
}

type ListModelProvidersForRoutingResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListModelProvidersForRoutingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListModelProvidersForRoutingResponse) String() string {
	return dara.Prettify(s)
}

func (s ListModelProvidersForRoutingResponse) GoString() string {
	return s.String()
}

func (s *ListModelProvidersForRoutingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListModelProvidersForRoutingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListModelProvidersForRoutingResponse) GetBody() *ListModelProvidersForRoutingResponseBody {
	return s.Body
}

func (s *ListModelProvidersForRoutingResponse) SetHeaders(v map[string]*string) *ListModelProvidersForRoutingResponse {
	s.Headers = v
	return s
}

func (s *ListModelProvidersForRoutingResponse) SetStatusCode(v int32) *ListModelProvidersForRoutingResponse {
	s.StatusCode = &v
	return s
}

func (s *ListModelProvidersForRoutingResponse) SetBody(v *ListModelProvidersForRoutingResponseBody) *ListModelProvidersForRoutingResponse {
	s.Body = v
	return s
}

func (s *ListModelProvidersForRoutingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
