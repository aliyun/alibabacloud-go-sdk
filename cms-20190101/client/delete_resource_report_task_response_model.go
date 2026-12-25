// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteResourceReportTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteResourceReportTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteResourceReportTaskResponse
	GetStatusCode() *int32
	SetBody(v *DeleteResourceReportTaskResponseBody) *DeleteResourceReportTaskResponse
	GetBody() *DeleteResourceReportTaskResponseBody
}

type DeleteResourceReportTaskResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteResourceReportTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteResourceReportTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteResourceReportTaskResponse) GoString() string {
	return s.String()
}

func (s *DeleteResourceReportTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteResourceReportTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteResourceReportTaskResponse) GetBody() *DeleteResourceReportTaskResponseBody {
	return s.Body
}

func (s *DeleteResourceReportTaskResponse) SetHeaders(v map[string]*string) *DeleteResourceReportTaskResponse {
	s.Headers = v
	return s
}

func (s *DeleteResourceReportTaskResponse) SetStatusCode(v int32) *DeleteResourceReportTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteResourceReportTaskResponse) SetBody(v *DeleteResourceReportTaskResponseBody) *DeleteResourceReportTaskResponse {
	s.Body = v
	return s
}

func (s *DeleteResourceReportTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
