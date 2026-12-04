// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveNetworkLinkResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveNetworkLinkResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveNetworkLinkResponse
	GetStatusCode() *int32
	SetBody(v *RemoveNetworkLinkResponseBody) *RemoveNetworkLinkResponse
	GetBody() *RemoveNetworkLinkResponseBody
}

type RemoveNetworkLinkResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveNetworkLinkResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveNetworkLinkResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveNetworkLinkResponse) GoString() string {
	return s.String()
}

func (s *RemoveNetworkLinkResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveNetworkLinkResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveNetworkLinkResponse) GetBody() *RemoveNetworkLinkResponseBody {
	return s.Body
}

func (s *RemoveNetworkLinkResponse) SetHeaders(v map[string]*string) *RemoveNetworkLinkResponse {
	s.Headers = v
	return s
}

func (s *RemoveNetworkLinkResponse) SetStatusCode(v int32) *RemoveNetworkLinkResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveNetworkLinkResponse) SetBody(v *RemoveNetworkLinkResponseBody) *RemoveNetworkLinkResponse {
	s.Body = v
	return s
}

func (s *RemoveNetworkLinkResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
