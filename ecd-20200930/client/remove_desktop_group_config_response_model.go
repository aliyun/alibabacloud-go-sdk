// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveDesktopGroupConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveDesktopGroupConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveDesktopGroupConfigResponse
	GetStatusCode() *int32
	SetBody(v *RemoveDesktopGroupConfigResponseBody) *RemoveDesktopGroupConfigResponse
	GetBody() *RemoveDesktopGroupConfigResponseBody
}

type RemoveDesktopGroupConfigResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveDesktopGroupConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveDesktopGroupConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveDesktopGroupConfigResponse) GoString() string {
	return s.String()
}

func (s *RemoveDesktopGroupConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveDesktopGroupConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveDesktopGroupConfigResponse) GetBody() *RemoveDesktopGroupConfigResponseBody {
	return s.Body
}

func (s *RemoveDesktopGroupConfigResponse) SetHeaders(v map[string]*string) *RemoveDesktopGroupConfigResponse {
	s.Headers = v
	return s
}

func (s *RemoveDesktopGroupConfigResponse) SetStatusCode(v int32) *RemoveDesktopGroupConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveDesktopGroupConfigResponse) SetBody(v *RemoveDesktopGroupConfigResponseBody) *RemoveDesktopGroupConfigResponse {
	s.Body = v
	return s
}

func (s *RemoveDesktopGroupConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
