// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayCacheDiskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateGatewayCacheDiskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateGatewayCacheDiskResponse
	GetStatusCode() *int32
	SetBody(v *CreateGatewayCacheDiskResponseBody) *CreateGatewayCacheDiskResponse
	GetBody() *CreateGatewayCacheDiskResponseBody
}

type CreateGatewayCacheDiskResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateGatewayCacheDiskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateGatewayCacheDiskResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayCacheDiskResponse) GoString() string {
	return s.String()
}

func (s *CreateGatewayCacheDiskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateGatewayCacheDiskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateGatewayCacheDiskResponse) GetBody() *CreateGatewayCacheDiskResponseBody {
	return s.Body
}

func (s *CreateGatewayCacheDiskResponse) SetHeaders(v map[string]*string) *CreateGatewayCacheDiskResponse {
	s.Headers = v
	return s
}

func (s *CreateGatewayCacheDiskResponse) SetStatusCode(v int32) *CreateGatewayCacheDiskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateGatewayCacheDiskResponse) SetBody(v *CreateGatewayCacheDiskResponseBody) *CreateGatewayCacheDiskResponse {
	s.Body = v
	return s
}

func (s *CreateGatewayCacheDiskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
