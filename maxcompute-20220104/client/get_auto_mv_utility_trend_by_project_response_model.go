// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoMvUtilityTrendByProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAutoMvUtilityTrendByProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAutoMvUtilityTrendByProjectResponse
	GetStatusCode() *int32
	SetBody(v *GetAutoMvUtilityTrendByProjectResponseBody) *GetAutoMvUtilityTrendByProjectResponse
	GetBody() *GetAutoMvUtilityTrendByProjectResponseBody
}

type GetAutoMvUtilityTrendByProjectResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAutoMvUtilityTrendByProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAutoMvUtilityTrendByProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvUtilityTrendByProjectResponse) GoString() string {
	return s.String()
}

func (s *GetAutoMvUtilityTrendByProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAutoMvUtilityTrendByProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAutoMvUtilityTrendByProjectResponse) GetBody() *GetAutoMvUtilityTrendByProjectResponseBody {
	return s.Body
}

func (s *GetAutoMvUtilityTrendByProjectResponse) SetHeaders(v map[string]*string) *GetAutoMvUtilityTrendByProjectResponse {
	s.Headers = v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectResponse) SetStatusCode(v int32) *GetAutoMvUtilityTrendByProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectResponse) SetBody(v *GetAutoMvUtilityTrendByProjectResponseBody) *GetAutoMvUtilityTrendByProjectResponse {
	s.Body = v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
