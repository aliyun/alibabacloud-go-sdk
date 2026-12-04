// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoMvUtilityTrendResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAutoMvUtilityTrendResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAutoMvUtilityTrendResponse
	GetStatusCode() *int32
	SetBody(v *GetAutoMvUtilityTrendResponseBody) *GetAutoMvUtilityTrendResponse
	GetBody() *GetAutoMvUtilityTrendResponseBody
}

type GetAutoMvUtilityTrendResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAutoMvUtilityTrendResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAutoMvUtilityTrendResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvUtilityTrendResponse) GoString() string {
	return s.String()
}

func (s *GetAutoMvUtilityTrendResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAutoMvUtilityTrendResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAutoMvUtilityTrendResponse) GetBody() *GetAutoMvUtilityTrendResponseBody {
	return s.Body
}

func (s *GetAutoMvUtilityTrendResponse) SetHeaders(v map[string]*string) *GetAutoMvUtilityTrendResponse {
	s.Headers = v
	return s
}

func (s *GetAutoMvUtilityTrendResponse) SetStatusCode(v int32) *GetAutoMvUtilityTrendResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAutoMvUtilityTrendResponse) SetBody(v *GetAutoMvUtilityTrendResponseBody) *GetAutoMvUtilityTrendResponse {
	s.Body = v
	return s
}

func (s *GetAutoMvUtilityTrendResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
