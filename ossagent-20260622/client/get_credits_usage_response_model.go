// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCreditsUsageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetCreditsUsageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetCreditsUsageResponse
	GetStatusCode() *int32
	SetBody(v *GetCreditsUsageResponseBody) *GetCreditsUsageResponse
	GetBody() *GetCreditsUsageResponseBody
}

type GetCreditsUsageResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetCreditsUsageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetCreditsUsageResponse) String() string {
	return dara.Prettify(s)
}

func (s GetCreditsUsageResponse) GoString() string {
	return s.String()
}

func (s *GetCreditsUsageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetCreditsUsageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetCreditsUsageResponse) GetBody() *GetCreditsUsageResponseBody {
	return s.Body
}

func (s *GetCreditsUsageResponse) SetHeaders(v map[string]*string) *GetCreditsUsageResponse {
	s.Headers = v
	return s
}

func (s *GetCreditsUsageResponse) SetStatusCode(v int32) *GetCreditsUsageResponse {
	s.StatusCode = &v
	return s
}

func (s *GetCreditsUsageResponse) SetBody(v *GetCreditsUsageResponseBody) *GetCreditsUsageResponse {
	s.Body = v
	return s
}

func (s *GetCreditsUsageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
