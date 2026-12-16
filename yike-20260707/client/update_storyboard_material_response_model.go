// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateStoryboardMaterialResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateStoryboardMaterialResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateStoryboardMaterialResponse
	GetStatusCode() *int32
	SetBody(v *UpdateStoryboardMaterialResponseBody) *UpdateStoryboardMaterialResponse
	GetBody() *UpdateStoryboardMaterialResponseBody
}

type UpdateStoryboardMaterialResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateStoryboardMaterialResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateStoryboardMaterialResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateStoryboardMaterialResponse) GoString() string {
	return s.String()
}

func (s *UpdateStoryboardMaterialResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateStoryboardMaterialResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateStoryboardMaterialResponse) GetBody() *UpdateStoryboardMaterialResponseBody {
	return s.Body
}

func (s *UpdateStoryboardMaterialResponse) SetHeaders(v map[string]*string) *UpdateStoryboardMaterialResponse {
	s.Headers = v
	return s
}

func (s *UpdateStoryboardMaterialResponse) SetStatusCode(v int32) *UpdateStoryboardMaterialResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateStoryboardMaterialResponse) SetBody(v *UpdateStoryboardMaterialResponseBody) *UpdateStoryboardMaterialResponse {
	s.Body = v
	return s
}

func (s *UpdateStoryboardMaterialResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
