// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAttackSurfaceStatisticsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAttackSurfaceStatisticsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAttackSurfaceStatisticsResponse
	GetStatusCode() *int32
	SetBody(v *GetAttackSurfaceStatisticsResponseBody) *GetAttackSurfaceStatisticsResponse
	GetBody() *GetAttackSurfaceStatisticsResponseBody
}

type GetAttackSurfaceStatisticsResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAttackSurfaceStatisticsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAttackSurfaceStatisticsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAttackSurfaceStatisticsResponse) GoString() string {
	return s.String()
}

func (s *GetAttackSurfaceStatisticsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAttackSurfaceStatisticsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAttackSurfaceStatisticsResponse) GetBody() *GetAttackSurfaceStatisticsResponseBody {
	return s.Body
}

func (s *GetAttackSurfaceStatisticsResponse) SetHeaders(v map[string]*string) *GetAttackSurfaceStatisticsResponse {
	s.Headers = v
	return s
}

func (s *GetAttackSurfaceStatisticsResponse) SetStatusCode(v int32) *GetAttackSurfaceStatisticsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAttackSurfaceStatisticsResponse) SetBody(v *GetAttackSurfaceStatisticsResponseBody) *GetAttackSurfaceStatisticsResponse {
	s.Body = v
	return s
}

func (s *GetAttackSurfaceStatisticsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
