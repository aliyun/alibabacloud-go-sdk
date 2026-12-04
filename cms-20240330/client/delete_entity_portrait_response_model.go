// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteEntityPortraitResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteEntityPortraitResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteEntityPortraitResponse
	GetStatusCode() *int32
	SetBody(v *DeleteEntityPortraitResponseBody) *DeleteEntityPortraitResponse
	GetBody() *DeleteEntityPortraitResponseBody
}

type DeleteEntityPortraitResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteEntityPortraitResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteEntityPortraitResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteEntityPortraitResponse) GoString() string {
	return s.String()
}

func (s *DeleteEntityPortraitResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteEntityPortraitResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteEntityPortraitResponse) GetBody() *DeleteEntityPortraitResponseBody {
	return s.Body
}

func (s *DeleteEntityPortraitResponse) SetHeaders(v map[string]*string) *DeleteEntityPortraitResponse {
	s.Headers = v
	return s
}

func (s *DeleteEntityPortraitResponse) SetStatusCode(v int32) *DeleteEntityPortraitResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteEntityPortraitResponse) SetBody(v *DeleteEntityPortraitResponseBody) *DeleteEntityPortraitResponse {
	s.Body = v
	return s
}

func (s *DeleteEntityPortraitResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
