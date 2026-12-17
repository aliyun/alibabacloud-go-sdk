// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddMediaConvertTemplateGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddMediaConvertTemplateGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddMediaConvertTemplateGroupResponse
	GetStatusCode() *int32
	SetBody(v *AddMediaConvertTemplateGroupResponseBody) *AddMediaConvertTemplateGroupResponse
	GetBody() *AddMediaConvertTemplateGroupResponseBody
}

type AddMediaConvertTemplateGroupResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddMediaConvertTemplateGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddMediaConvertTemplateGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s AddMediaConvertTemplateGroupResponse) GoString() string {
	return s.String()
}

func (s *AddMediaConvertTemplateGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddMediaConvertTemplateGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddMediaConvertTemplateGroupResponse) GetBody() *AddMediaConvertTemplateGroupResponseBody {
	return s.Body
}

func (s *AddMediaConvertTemplateGroupResponse) SetHeaders(v map[string]*string) *AddMediaConvertTemplateGroupResponse {
	s.Headers = v
	return s
}

func (s *AddMediaConvertTemplateGroupResponse) SetStatusCode(v int32) *AddMediaConvertTemplateGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *AddMediaConvertTemplateGroupResponse) SetBody(v *AddMediaConvertTemplateGroupResponseBody) *AddMediaConvertTemplateGroupResponse {
	s.Body = v
	return s
}

func (s *AddMediaConvertTemplateGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
