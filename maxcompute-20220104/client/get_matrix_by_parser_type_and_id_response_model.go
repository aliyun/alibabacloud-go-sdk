// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMatrixByParserTypeAndIdResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMatrixByParserTypeAndIdResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMatrixByParserTypeAndIdResponse
	GetStatusCode() *int32
	SetBody(v *GetMatrixByParserTypeAndIdResponseBody) *GetMatrixByParserTypeAndIdResponse
	GetBody() *GetMatrixByParserTypeAndIdResponseBody
}

type GetMatrixByParserTypeAndIdResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMatrixByParserTypeAndIdResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMatrixByParserTypeAndIdResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMatrixByParserTypeAndIdResponse) GoString() string {
	return s.String()
}

func (s *GetMatrixByParserTypeAndIdResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMatrixByParserTypeAndIdResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMatrixByParserTypeAndIdResponse) GetBody() *GetMatrixByParserTypeAndIdResponseBody {
	return s.Body
}

func (s *GetMatrixByParserTypeAndIdResponse) SetHeaders(v map[string]*string) *GetMatrixByParserTypeAndIdResponse {
	s.Headers = v
	return s
}

func (s *GetMatrixByParserTypeAndIdResponse) SetStatusCode(v int32) *GetMatrixByParserTypeAndIdResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdResponse) SetBody(v *GetMatrixByParserTypeAndIdResponseBody) *GetMatrixByParserTypeAndIdResponse {
	s.Body = v
	return s
}

func (s *GetMatrixByParserTypeAndIdResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
