// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLineageLogicalObjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetLineageLogicalObjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetLineageLogicalObjectResponse
	GetStatusCode() *int32
	SetBody(v *GetLineageLogicalObjectResponseBody) *GetLineageLogicalObjectResponse
	GetBody() *GetLineageLogicalObjectResponseBody
}

type GetLineageLogicalObjectResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetLineageLogicalObjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetLineageLogicalObjectResponse) String() string {
	return dara.Prettify(s)
}

func (s GetLineageLogicalObjectResponse) GoString() string {
	return s.String()
}

func (s *GetLineageLogicalObjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetLineageLogicalObjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetLineageLogicalObjectResponse) GetBody() *GetLineageLogicalObjectResponseBody {
	return s.Body
}

func (s *GetLineageLogicalObjectResponse) SetHeaders(v map[string]*string) *GetLineageLogicalObjectResponse {
	s.Headers = v
	return s
}

func (s *GetLineageLogicalObjectResponse) SetStatusCode(v int32) *GetLineageLogicalObjectResponse {
	s.StatusCode = &v
	return s
}

func (s *GetLineageLogicalObjectResponse) SetBody(v *GetLineageLogicalObjectResponseBody) *GetLineageLogicalObjectResponse {
	s.Body = v
	return s
}

func (s *GetLineageLogicalObjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
