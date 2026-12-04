// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetNetworkLinkResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetNetworkLinkResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetNetworkLinkResponse
	GetStatusCode() *int32
	SetBody(v *GetNetworkLinkResponseBody) *GetNetworkLinkResponse
	GetBody() *GetNetworkLinkResponseBody
}

type GetNetworkLinkResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetNetworkLinkResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetNetworkLinkResponse) String() string {
	return dara.Prettify(s)
}

func (s GetNetworkLinkResponse) GoString() string {
	return s.String()
}

func (s *GetNetworkLinkResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetNetworkLinkResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetNetworkLinkResponse) GetBody() *GetNetworkLinkResponseBody {
	return s.Body
}

func (s *GetNetworkLinkResponse) SetHeaders(v map[string]*string) *GetNetworkLinkResponse {
	s.Headers = v
	return s
}

func (s *GetNetworkLinkResponse) SetStatusCode(v int32) *GetNetworkLinkResponse {
	s.StatusCode = &v
	return s
}

func (s *GetNetworkLinkResponse) SetBody(v *GetNetworkLinkResponseBody) *GetNetworkLinkResponse {
	s.Body = v
	return s
}

func (s *GetNetworkLinkResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
