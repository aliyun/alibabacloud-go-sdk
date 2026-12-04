// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoMvUtilityResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAutoMvUtilityResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAutoMvUtilityResponse
	GetStatusCode() *int32
	SetBody(v *GetAutoMvUtilityResponseBody) *GetAutoMvUtilityResponse
	GetBody() *GetAutoMvUtilityResponseBody
}

type GetAutoMvUtilityResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAutoMvUtilityResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAutoMvUtilityResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvUtilityResponse) GoString() string {
	return s.String()
}

func (s *GetAutoMvUtilityResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAutoMvUtilityResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAutoMvUtilityResponse) GetBody() *GetAutoMvUtilityResponseBody {
	return s.Body
}

func (s *GetAutoMvUtilityResponse) SetHeaders(v map[string]*string) *GetAutoMvUtilityResponse {
	s.Headers = v
	return s
}

func (s *GetAutoMvUtilityResponse) SetStatusCode(v int32) *GetAutoMvUtilityResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAutoMvUtilityResponse) SetBody(v *GetAutoMvUtilityResponseBody) *GetAutoMvUtilityResponse {
	s.Body = v
	return s
}

func (s *GetAutoMvUtilityResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
