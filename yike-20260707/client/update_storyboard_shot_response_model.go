// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateStoryboardShotResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateStoryboardShotResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateStoryboardShotResponse
	GetStatusCode() *int32
	SetBody(v *UpdateStoryboardShotResponseBody) *UpdateStoryboardShotResponse
	GetBody() *UpdateStoryboardShotResponseBody
}

type UpdateStoryboardShotResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateStoryboardShotResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateStoryboardShotResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateStoryboardShotResponse) GoString() string {
	return s.String()
}

func (s *UpdateStoryboardShotResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateStoryboardShotResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateStoryboardShotResponse) GetBody() *UpdateStoryboardShotResponseBody {
	return s.Body
}

func (s *UpdateStoryboardShotResponse) SetHeaders(v map[string]*string) *UpdateStoryboardShotResponse {
	s.Headers = v
	return s
}

func (s *UpdateStoryboardShotResponse) SetStatusCode(v int32) *UpdateStoryboardShotResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateStoryboardShotResponse) SetBody(v *UpdateStoryboardShotResponseBody) *UpdateStoryboardShotResponse {
	s.Body = v
	return s
}

func (s *UpdateStoryboardShotResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
