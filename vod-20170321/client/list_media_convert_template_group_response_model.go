// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMediaConvertTemplateGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListMediaConvertTemplateGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListMediaConvertTemplateGroupResponse
	GetStatusCode() *int32
	SetBody(v *ListMediaConvertTemplateGroupResponseBody) *ListMediaConvertTemplateGroupResponse
	GetBody() *ListMediaConvertTemplateGroupResponseBody
}

type ListMediaConvertTemplateGroupResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListMediaConvertTemplateGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListMediaConvertTemplateGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s ListMediaConvertTemplateGroupResponse) GoString() string {
	return s.String()
}

func (s *ListMediaConvertTemplateGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListMediaConvertTemplateGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListMediaConvertTemplateGroupResponse) GetBody() *ListMediaConvertTemplateGroupResponseBody {
	return s.Body
}

func (s *ListMediaConvertTemplateGroupResponse) SetHeaders(v map[string]*string) *ListMediaConvertTemplateGroupResponse {
	s.Headers = v
	return s
}

func (s *ListMediaConvertTemplateGroupResponse) SetStatusCode(v int32) *ListMediaConvertTemplateGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *ListMediaConvertTemplateGroupResponse) SetBody(v *ListMediaConvertTemplateGroupResponseBody) *ListMediaConvertTemplateGroupResponse {
	s.Body = v
	return s
}

func (s *ListMediaConvertTemplateGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
