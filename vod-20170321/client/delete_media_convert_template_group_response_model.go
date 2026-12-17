// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMediaConvertTemplateGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteMediaConvertTemplateGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteMediaConvertTemplateGroupResponse
	GetStatusCode() *int32
	SetBody(v *DeleteMediaConvertTemplateGroupResponseBody) *DeleteMediaConvertTemplateGroupResponse
	GetBody() *DeleteMediaConvertTemplateGroupResponseBody
}

type DeleteMediaConvertTemplateGroupResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteMediaConvertTemplateGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteMediaConvertTemplateGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteMediaConvertTemplateGroupResponse) GoString() string {
	return s.String()
}

func (s *DeleteMediaConvertTemplateGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteMediaConvertTemplateGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteMediaConvertTemplateGroupResponse) GetBody() *DeleteMediaConvertTemplateGroupResponseBody {
	return s.Body
}

func (s *DeleteMediaConvertTemplateGroupResponse) SetHeaders(v map[string]*string) *DeleteMediaConvertTemplateGroupResponse {
	s.Headers = v
	return s
}

func (s *DeleteMediaConvertTemplateGroupResponse) SetStatusCode(v int32) *DeleteMediaConvertTemplateGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteMediaConvertTemplateGroupResponse) SetBody(v *DeleteMediaConvertTemplateGroupResponseBody) *DeleteMediaConvertTemplateGroupResponse {
	s.Body = v
	return s
}

func (s *DeleteMediaConvertTemplateGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
