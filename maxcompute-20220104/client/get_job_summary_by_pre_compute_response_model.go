// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobSummaryByPreComputeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetJobSummaryByPreComputeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetJobSummaryByPreComputeResponse
	GetStatusCode() *int32
	SetBody(v *GetJobSummaryByPreComputeResponseBody) *GetJobSummaryByPreComputeResponse
	GetBody() *GetJobSummaryByPreComputeResponseBody
}

type GetJobSummaryByPreComputeResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetJobSummaryByPreComputeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetJobSummaryByPreComputeResponse) String() string {
	return dara.Prettify(s)
}

func (s GetJobSummaryByPreComputeResponse) GoString() string {
	return s.String()
}

func (s *GetJobSummaryByPreComputeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetJobSummaryByPreComputeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetJobSummaryByPreComputeResponse) GetBody() *GetJobSummaryByPreComputeResponseBody {
	return s.Body
}

func (s *GetJobSummaryByPreComputeResponse) SetHeaders(v map[string]*string) *GetJobSummaryByPreComputeResponse {
	s.Headers = v
	return s
}

func (s *GetJobSummaryByPreComputeResponse) SetStatusCode(v int32) *GetJobSummaryByPreComputeResponse {
	s.StatusCode = &v
	return s
}

func (s *GetJobSummaryByPreComputeResponse) SetBody(v *GetJobSummaryByPreComputeResponseBody) *GetJobSummaryByPreComputeResponse {
	s.Body = v
	return s
}

func (s *GetJobSummaryByPreComputeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
