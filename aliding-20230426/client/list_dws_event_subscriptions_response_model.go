// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDwsEventSubscriptionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListDwsEventSubscriptionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListDwsEventSubscriptionsResponse
	GetStatusCode() *int32
	SetBody(v *ListDwsEventSubscriptionsResponseBody) *ListDwsEventSubscriptionsResponse
	GetBody() *ListDwsEventSubscriptionsResponseBody
}

type ListDwsEventSubscriptionsResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListDwsEventSubscriptionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListDwsEventSubscriptionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListDwsEventSubscriptionsResponse) GoString() string {
	return s.String()
}

func (s *ListDwsEventSubscriptionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListDwsEventSubscriptionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListDwsEventSubscriptionsResponse) GetBody() *ListDwsEventSubscriptionsResponseBody {
	return s.Body
}

func (s *ListDwsEventSubscriptionsResponse) SetHeaders(v map[string]*string) *ListDwsEventSubscriptionsResponse {
	s.Headers = v
	return s
}

func (s *ListDwsEventSubscriptionsResponse) SetStatusCode(v int32) *ListDwsEventSubscriptionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponse) SetBody(v *ListDwsEventSubscriptionsResponseBody) *ListDwsEventSubscriptionsResponse {
	s.Body = v
	return s
}

func (s *ListDwsEventSubscriptionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
