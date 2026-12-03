// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetImageBuildResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetImageBuildResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetImageBuildResponse
	GetStatusCode() *int32
	SetBody(v *GetImageBuildResponseBody) *GetImageBuildResponse
	GetBody() *GetImageBuildResponseBody
}

type GetImageBuildResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetImageBuildResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetImageBuildResponse) String() string {
	return dara.Prettify(s)
}

func (s GetImageBuildResponse) GoString() string {
	return s.String()
}

func (s *GetImageBuildResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetImageBuildResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetImageBuildResponse) GetBody() *GetImageBuildResponseBody {
	return s.Body
}

func (s *GetImageBuildResponse) SetHeaders(v map[string]*string) *GetImageBuildResponse {
	s.Headers = v
	return s
}

func (s *GetImageBuildResponse) SetStatusCode(v int32) *GetImageBuildResponse {
	s.StatusCode = &v
	return s
}

func (s *GetImageBuildResponse) SetBody(v *GetImageBuildResponseBody) *GetImageBuildResponse {
	s.Body = v
	return s
}

func (s *GetImageBuildResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
