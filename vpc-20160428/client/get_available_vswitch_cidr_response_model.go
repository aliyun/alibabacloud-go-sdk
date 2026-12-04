// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAvailableVSwitchCidrResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAvailableVSwitchCidrResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAvailableVSwitchCidrResponse
	GetStatusCode() *int32
	SetBody(v *GetAvailableVSwitchCidrResponseBody) *GetAvailableVSwitchCidrResponse
	GetBody() *GetAvailableVSwitchCidrResponseBody
}

type GetAvailableVSwitchCidrResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAvailableVSwitchCidrResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAvailableVSwitchCidrResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAvailableVSwitchCidrResponse) GoString() string {
	return s.String()
}

func (s *GetAvailableVSwitchCidrResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAvailableVSwitchCidrResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAvailableVSwitchCidrResponse) GetBody() *GetAvailableVSwitchCidrResponseBody {
	return s.Body
}

func (s *GetAvailableVSwitchCidrResponse) SetHeaders(v map[string]*string) *GetAvailableVSwitchCidrResponse {
	s.Headers = v
	return s
}

func (s *GetAvailableVSwitchCidrResponse) SetStatusCode(v int32) *GetAvailableVSwitchCidrResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAvailableVSwitchCidrResponse) SetBody(v *GetAvailableVSwitchCidrResponseBody) *GetAvailableVSwitchCidrResponse {
	s.Body = v
	return s
}

func (s *GetAvailableVSwitchCidrResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
