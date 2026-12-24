// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetBizConditionVersionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetBizConditionVersionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetBizConditionVersionResponse
	GetStatusCode() *int32
	SetBody(v *GetBizConditionVersionResponseBody) *GetBizConditionVersionResponse
	GetBody() *GetBizConditionVersionResponseBody
}

type GetBizConditionVersionResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetBizConditionVersionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetBizConditionVersionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionVersionResponse) GoString() string {
	return s.String()
}

func (s *GetBizConditionVersionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetBizConditionVersionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetBizConditionVersionResponse) GetBody() *GetBizConditionVersionResponseBody {
	return s.Body
}

func (s *GetBizConditionVersionResponse) SetHeaders(v map[string]*string) *GetBizConditionVersionResponse {
	s.Headers = v
	return s
}

func (s *GetBizConditionVersionResponse) SetStatusCode(v int32) *GetBizConditionVersionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetBizConditionVersionResponse) SetBody(v *GetBizConditionVersionResponseBody) *GetBizConditionVersionResponse {
	s.Body = v
	return s
}

func (s *GetBizConditionVersionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
