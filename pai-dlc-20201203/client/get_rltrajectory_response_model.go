// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLTrajectoryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetRLTrajectoryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetRLTrajectoryResponse
	GetStatusCode() *int32
	SetBody(v *GetRLTrajectoryResponseBody) *GetRLTrajectoryResponse
	GetBody() *GetRLTrajectoryResponseBody
}

type GetRLTrajectoryResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetRLTrajectoryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetRLTrajectoryResponse) String() string {
	return dara.Prettify(s)
}

func (s GetRLTrajectoryResponse) GoString() string {
	return s.String()
}

func (s *GetRLTrajectoryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetRLTrajectoryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetRLTrajectoryResponse) GetBody() *GetRLTrajectoryResponseBody {
	return s.Body
}

func (s *GetRLTrajectoryResponse) SetHeaders(v map[string]*string) *GetRLTrajectoryResponse {
	s.Headers = v
	return s
}

func (s *GetRLTrajectoryResponse) SetStatusCode(v int32) *GetRLTrajectoryResponse {
	s.StatusCode = &v
	return s
}

func (s *GetRLTrajectoryResponse) SetBody(v *GetRLTrajectoryResponseBody) *GetRLTrajectoryResponse {
	s.Body = v
	return s
}

func (s *GetRLTrajectoryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
