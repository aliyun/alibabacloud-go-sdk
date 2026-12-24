// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpBatchCreateTasksResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpBatchCreateTasksResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpBatchCreateTasksResponse
	GetStatusCode() *int32
	SetBody(v *SddpBatchCreateTasksResponseBody) *SddpBatchCreateTasksResponse
	GetBody() *SddpBatchCreateTasksResponseBody
}

type SddpBatchCreateTasksResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpBatchCreateTasksResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpBatchCreateTasksResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpBatchCreateTasksResponse) GoString() string {
	return s.String()
}

func (s *SddpBatchCreateTasksResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpBatchCreateTasksResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpBatchCreateTasksResponse) GetBody() *SddpBatchCreateTasksResponseBody {
	return s.Body
}

func (s *SddpBatchCreateTasksResponse) SetHeaders(v map[string]*string) *SddpBatchCreateTasksResponse {
	s.Headers = v
	return s
}

func (s *SddpBatchCreateTasksResponse) SetStatusCode(v int32) *SddpBatchCreateTasksResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpBatchCreateTasksResponse) SetBody(v *SddpBatchCreateTasksResponseBody) *SddpBatchCreateTasksResponse {
	s.Body = v
	return s
}

func (s *SddpBatchCreateTasksResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
