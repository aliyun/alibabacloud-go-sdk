// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStoryboardTaskStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetStoryboardTaskStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetStoryboardTaskStatusResponse
	GetStatusCode() *int32
	SetBody(v *GetStoryboardTaskStatusResponseBody) *GetStoryboardTaskStatusResponse
	GetBody() *GetStoryboardTaskStatusResponseBody
}

type GetStoryboardTaskStatusResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetStoryboardTaskStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetStoryboardTaskStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s GetStoryboardTaskStatusResponse) GoString() string {
	return s.String()
}

func (s *GetStoryboardTaskStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetStoryboardTaskStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetStoryboardTaskStatusResponse) GetBody() *GetStoryboardTaskStatusResponseBody {
	return s.Body
}

func (s *GetStoryboardTaskStatusResponse) SetHeaders(v map[string]*string) *GetStoryboardTaskStatusResponse {
	s.Headers = v
	return s
}

func (s *GetStoryboardTaskStatusResponse) SetStatusCode(v int32) *GetStoryboardTaskStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *GetStoryboardTaskStatusResponse) SetBody(v *GetStoryboardTaskStatusResponseBody) *GetStoryboardTaskStatusResponse {
	s.Body = v
	return s
}

func (s *GetStoryboardTaskStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
