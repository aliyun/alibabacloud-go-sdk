// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveCodeCommonUseLogResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SaveCodeCommonUseLogResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SaveCodeCommonUseLogResponse
	GetStatusCode() *int32
	SetBody(v *SaveCodeCommonUseLogResponseBody) *SaveCodeCommonUseLogResponse
	GetBody() *SaveCodeCommonUseLogResponseBody
}

type SaveCodeCommonUseLogResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SaveCodeCommonUseLogResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SaveCodeCommonUseLogResponse) String() string {
	return dara.Prettify(s)
}

func (s SaveCodeCommonUseLogResponse) GoString() string {
	return s.String()
}

func (s *SaveCodeCommonUseLogResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SaveCodeCommonUseLogResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SaveCodeCommonUseLogResponse) GetBody() *SaveCodeCommonUseLogResponseBody {
	return s.Body
}

func (s *SaveCodeCommonUseLogResponse) SetHeaders(v map[string]*string) *SaveCodeCommonUseLogResponse {
	s.Headers = v
	return s
}

func (s *SaveCodeCommonUseLogResponse) SetStatusCode(v int32) *SaveCodeCommonUseLogResponse {
	s.StatusCode = &v
	return s
}

func (s *SaveCodeCommonUseLogResponse) SetBody(v *SaveCodeCommonUseLogResponseBody) *SaveCodeCommonUseLogResponse {
	s.Body = v
	return s
}

func (s *SaveCodeCommonUseLogResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
