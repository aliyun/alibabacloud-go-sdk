// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterUtilityResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAutoClusterUtilityResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAutoClusterUtilityResponse
	GetStatusCode() *int32
	SetBody(v *GetAutoClusterUtilityResponseBody) *GetAutoClusterUtilityResponse
	GetBody() *GetAutoClusterUtilityResponseBody
}

type GetAutoClusterUtilityResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAutoClusterUtilityResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAutoClusterUtilityResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterUtilityResponse) GoString() string {
	return s.String()
}

func (s *GetAutoClusterUtilityResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAutoClusterUtilityResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAutoClusterUtilityResponse) GetBody() *GetAutoClusterUtilityResponseBody {
	return s.Body
}

func (s *GetAutoClusterUtilityResponse) SetHeaders(v map[string]*string) *GetAutoClusterUtilityResponse {
	s.Headers = v
	return s
}

func (s *GetAutoClusterUtilityResponse) SetStatusCode(v int32) *GetAutoClusterUtilityResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAutoClusterUtilityResponse) SetBody(v *GetAutoClusterUtilityResponseBody) *GetAutoClusterUtilityResponse {
	s.Body = v
	return s
}

func (s *GetAutoClusterUtilityResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
