// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionScanResultResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSessionScanResultResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSessionScanResultResponse
	GetStatusCode() *int32
	SetBody(v *GetSessionScanResultResponseBody) *GetSessionScanResultResponse
	GetBody() *GetSessionScanResultResponseBody
}

type GetSessionScanResultResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSessionScanResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSessionScanResultResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanResultResponse) GoString() string {
	return s.String()
}

func (s *GetSessionScanResultResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSessionScanResultResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSessionScanResultResponse) GetBody() *GetSessionScanResultResponseBody {
	return s.Body
}

func (s *GetSessionScanResultResponse) SetHeaders(v map[string]*string) *GetSessionScanResultResponse {
	s.Headers = v
	return s
}

func (s *GetSessionScanResultResponse) SetStatusCode(v int32) *GetSessionScanResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSessionScanResultResponse) SetBody(v *GetSessionScanResultResponseBody) *GetSessionScanResultResponse {
	s.Body = v
	return s
}

func (s *GetSessionScanResultResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
