// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMediaConvertTemplateGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMediaConvertTemplateGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMediaConvertTemplateGroupResponse
	GetStatusCode() *int32
	SetBody(v *GetMediaConvertTemplateGroupResponseBody) *GetMediaConvertTemplateGroupResponse
	GetBody() *GetMediaConvertTemplateGroupResponseBody
}

type GetMediaConvertTemplateGroupResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMediaConvertTemplateGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMediaConvertTemplateGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMediaConvertTemplateGroupResponse) GoString() string {
	return s.String()
}

func (s *GetMediaConvertTemplateGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMediaConvertTemplateGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMediaConvertTemplateGroupResponse) GetBody() *GetMediaConvertTemplateGroupResponseBody {
	return s.Body
}

func (s *GetMediaConvertTemplateGroupResponse) SetHeaders(v map[string]*string) *GetMediaConvertTemplateGroupResponse {
	s.Headers = v
	return s
}

func (s *GetMediaConvertTemplateGroupResponse) SetStatusCode(v int32) *GetMediaConvertTemplateGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponse) SetBody(v *GetMediaConvertTemplateGroupResponseBody) *GetMediaConvertTemplateGroupResponse {
	s.Body = v
	return s
}

func (s *GetMediaConvertTemplateGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
