// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFindingsStatisticsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetFindingsStatisticsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetFindingsStatisticsResponse
	GetStatusCode() *int32
	SetBody(v *GetFindingsStatisticsResponseBody) *GetFindingsStatisticsResponse
	GetBody() *GetFindingsStatisticsResponseBody
}

type GetFindingsStatisticsResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetFindingsStatisticsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetFindingsStatisticsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetFindingsStatisticsResponse) GoString() string {
	return s.String()
}

func (s *GetFindingsStatisticsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetFindingsStatisticsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetFindingsStatisticsResponse) GetBody() *GetFindingsStatisticsResponseBody {
	return s.Body
}

func (s *GetFindingsStatisticsResponse) SetHeaders(v map[string]*string) *GetFindingsStatisticsResponse {
	s.Headers = v
	return s
}

func (s *GetFindingsStatisticsResponse) SetStatusCode(v int32) *GetFindingsStatisticsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetFindingsStatisticsResponse) SetBody(v *GetFindingsStatisticsResponseBody) *GetFindingsStatisticsResponse {
	s.Body = v
	return s
}

func (s *GetFindingsStatisticsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
