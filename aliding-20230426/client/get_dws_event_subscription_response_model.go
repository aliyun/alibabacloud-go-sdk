// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDwsEventSubscriptionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetDwsEventSubscriptionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetDwsEventSubscriptionResponse
	GetStatusCode() *int32
	SetBody(v *GetDwsEventSubscriptionResponseBody) *GetDwsEventSubscriptionResponse
	GetBody() *GetDwsEventSubscriptionResponseBody
}

type GetDwsEventSubscriptionResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetDwsEventSubscriptionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetDwsEventSubscriptionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetDwsEventSubscriptionResponse) GoString() string {
	return s.String()
}

func (s *GetDwsEventSubscriptionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetDwsEventSubscriptionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetDwsEventSubscriptionResponse) GetBody() *GetDwsEventSubscriptionResponseBody {
	return s.Body
}

func (s *GetDwsEventSubscriptionResponse) SetHeaders(v map[string]*string) *GetDwsEventSubscriptionResponse {
	s.Headers = v
	return s
}

func (s *GetDwsEventSubscriptionResponse) SetStatusCode(v int32) *GetDwsEventSubscriptionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetDwsEventSubscriptionResponse) SetBody(v *GetDwsEventSubscriptionResponseBody) *GetDwsEventSubscriptionResponse {
	s.Body = v
	return s
}

func (s *GetDwsEventSubscriptionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
