// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpUpdateTaskStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpUpdateTaskStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpUpdateTaskStatusResponse
	GetStatusCode() *int32
	SetBody(v *SddpUpdateTaskStatusResponseBody) *SddpUpdateTaskStatusResponse
	GetBody() *SddpUpdateTaskStatusResponseBody
}

type SddpUpdateTaskStatusResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpUpdateTaskStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpUpdateTaskStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpUpdateTaskStatusResponse) GoString() string {
	return s.String()
}

func (s *SddpUpdateTaskStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpUpdateTaskStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpUpdateTaskStatusResponse) GetBody() *SddpUpdateTaskStatusResponseBody {
	return s.Body
}

func (s *SddpUpdateTaskStatusResponse) SetHeaders(v map[string]*string) *SddpUpdateTaskStatusResponse {
	s.Headers = v
	return s
}

func (s *SddpUpdateTaskStatusResponse) SetStatusCode(v int32) *SddpUpdateTaskStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpUpdateTaskStatusResponse) SetBody(v *SddpUpdateTaskStatusResponseBody) *SddpUpdateTaskStatusResponse {
	s.Body = v
	return s
}

func (s *SddpUpdateTaskStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
