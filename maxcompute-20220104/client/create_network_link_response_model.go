// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNetworkLinkResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateNetworkLinkResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateNetworkLinkResponse
	GetStatusCode() *int32
	SetBody(v *CreateNetworkLinkResponseBody) *CreateNetworkLinkResponse
	GetBody() *CreateNetworkLinkResponseBody
}

type CreateNetworkLinkResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateNetworkLinkResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateNetworkLinkResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateNetworkLinkResponse) GoString() string {
	return s.String()
}

func (s *CreateNetworkLinkResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateNetworkLinkResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateNetworkLinkResponse) GetBody() *CreateNetworkLinkResponseBody {
	return s.Body
}

func (s *CreateNetworkLinkResponse) SetHeaders(v map[string]*string) *CreateNetworkLinkResponse {
	s.Headers = v
	return s
}

func (s *CreateNetworkLinkResponse) SetStatusCode(v int32) *CreateNetworkLinkResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateNetworkLinkResponse) SetBody(v *CreateNetworkLinkResponseBody) *CreateNetworkLinkResponse {
	s.Body = v
	return s
}

func (s *CreateNetworkLinkResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
