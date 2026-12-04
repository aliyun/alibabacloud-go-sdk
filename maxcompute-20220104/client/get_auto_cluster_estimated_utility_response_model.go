// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterEstimatedUtilityResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAutoClusterEstimatedUtilityResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAutoClusterEstimatedUtilityResponse
	GetStatusCode() *int32
	SetBody(v *GetAutoClusterEstimatedUtilityResponseBody) *GetAutoClusterEstimatedUtilityResponse
	GetBody() *GetAutoClusterEstimatedUtilityResponseBody
}

type GetAutoClusterEstimatedUtilityResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAutoClusterEstimatedUtilityResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAutoClusterEstimatedUtilityResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterEstimatedUtilityResponse) GoString() string {
	return s.String()
}

func (s *GetAutoClusterEstimatedUtilityResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAutoClusterEstimatedUtilityResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAutoClusterEstimatedUtilityResponse) GetBody() *GetAutoClusterEstimatedUtilityResponseBody {
	return s.Body
}

func (s *GetAutoClusterEstimatedUtilityResponse) SetHeaders(v map[string]*string) *GetAutoClusterEstimatedUtilityResponse {
	s.Headers = v
	return s
}

func (s *GetAutoClusterEstimatedUtilityResponse) SetStatusCode(v int32) *GetAutoClusterEstimatedUtilityResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityResponse) SetBody(v *GetAutoClusterEstimatedUtilityResponseBody) *GetAutoClusterEstimatedUtilityResponse {
	s.Body = v
	return s
}

func (s *GetAutoClusterEstimatedUtilityResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
