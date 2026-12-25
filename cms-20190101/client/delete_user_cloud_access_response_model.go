// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteUserCloudAccessResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteUserCloudAccessResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteUserCloudAccessResponse
	GetStatusCode() *int32
	SetBody(v *DeleteUserCloudAccessResponseBody) *DeleteUserCloudAccessResponse
	GetBody() *DeleteUserCloudAccessResponseBody
}

type DeleteUserCloudAccessResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteUserCloudAccessResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteUserCloudAccessResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteUserCloudAccessResponse) GoString() string {
	return s.String()
}

func (s *DeleteUserCloudAccessResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteUserCloudAccessResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteUserCloudAccessResponse) GetBody() *DeleteUserCloudAccessResponseBody {
	return s.Body
}

func (s *DeleteUserCloudAccessResponse) SetHeaders(v map[string]*string) *DeleteUserCloudAccessResponse {
	s.Headers = v
	return s
}

func (s *DeleteUserCloudAccessResponse) SetStatusCode(v int32) *DeleteUserCloudAccessResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteUserCloudAccessResponse) SetBody(v *DeleteUserCloudAccessResponseBody) *DeleteUserCloudAccessResponse {
	s.Body = v
	return s
}

func (s *DeleteUserCloudAccessResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
