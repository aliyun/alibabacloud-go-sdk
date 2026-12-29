// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetQuotaApplicationProgressInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetQuotaApplicationProgressInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetQuotaApplicationProgressInfoResponse
	GetStatusCode() *int32
	SetBody(v *GetQuotaApplicationProgressInfoResponseBody) *GetQuotaApplicationProgressInfoResponse
	GetBody() *GetQuotaApplicationProgressInfoResponseBody
}

type GetQuotaApplicationProgressInfoResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetQuotaApplicationProgressInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetQuotaApplicationProgressInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaApplicationProgressInfoResponse) GoString() string {
	return s.String()
}

func (s *GetQuotaApplicationProgressInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetQuotaApplicationProgressInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetQuotaApplicationProgressInfoResponse) GetBody() *GetQuotaApplicationProgressInfoResponseBody {
	return s.Body
}

func (s *GetQuotaApplicationProgressInfoResponse) SetHeaders(v map[string]*string) *GetQuotaApplicationProgressInfoResponse {
	s.Headers = v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponse) SetStatusCode(v int32) *GetQuotaApplicationProgressInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponse) SetBody(v *GetQuotaApplicationProgressInfoResponseBody) *GetQuotaApplicationProgressInfoResponse {
	s.Body = v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
