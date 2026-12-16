// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveAppProductAtomicResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SaveAppProductAtomicResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SaveAppProductAtomicResponse
	GetStatusCode() *int32
	SetBody(v *SaveAppProductAtomicResponseBody) *SaveAppProductAtomicResponse
	GetBody() *SaveAppProductAtomicResponseBody
}

type SaveAppProductAtomicResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SaveAppProductAtomicResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SaveAppProductAtomicResponse) String() string {
	return dara.Prettify(s)
}

func (s SaveAppProductAtomicResponse) GoString() string {
	return s.String()
}

func (s *SaveAppProductAtomicResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SaveAppProductAtomicResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SaveAppProductAtomicResponse) GetBody() *SaveAppProductAtomicResponseBody {
	return s.Body
}

func (s *SaveAppProductAtomicResponse) SetHeaders(v map[string]*string) *SaveAppProductAtomicResponse {
	s.Headers = v
	return s
}

func (s *SaveAppProductAtomicResponse) SetStatusCode(v int32) *SaveAppProductAtomicResponse {
	s.StatusCode = &v
	return s
}

func (s *SaveAppProductAtomicResponse) SetBody(v *SaveAppProductAtomicResponseBody) *SaveAppProductAtomicResponse {
	s.Body = v
	return s
}

func (s *SaveAppProductAtomicResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
