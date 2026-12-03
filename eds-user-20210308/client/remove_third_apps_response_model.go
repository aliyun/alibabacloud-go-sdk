// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveThirdAppsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveThirdAppsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveThirdAppsResponse
	GetStatusCode() *int32
	SetBody(v *RemoveThirdAppsResponseBody) *RemoveThirdAppsResponse
	GetBody() *RemoveThirdAppsResponseBody
}

type RemoveThirdAppsResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveThirdAppsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveThirdAppsResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveThirdAppsResponse) GoString() string {
	return s.String()
}

func (s *RemoveThirdAppsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveThirdAppsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveThirdAppsResponse) GetBody() *RemoveThirdAppsResponseBody {
	return s.Body
}

func (s *RemoveThirdAppsResponse) SetHeaders(v map[string]*string) *RemoveThirdAppsResponse {
	s.Headers = v
	return s
}

func (s *RemoveThirdAppsResponse) SetStatusCode(v int32) *RemoveThirdAppsResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveThirdAppsResponse) SetBody(v *RemoveThirdAppsResponseBody) *RemoveThirdAppsResponse {
	s.Body = v
	return s
}

func (s *RemoveThirdAppsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
