// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAssetAnswerSSEResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AssetAnswerSSEResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AssetAnswerSSEResponse
	GetStatusCode() *int32
	SetId(v string) *AssetAnswerSSEResponse
	GetId() *string
	SetEvent(v string) *AssetAnswerSSEResponse
	GetEvent() *string
	SetBody(v *AssetAnswerSSEResponseBody) *AssetAnswerSSEResponse
	GetBody() *AssetAnswerSSEResponseBody
}

type AssetAnswerSSEResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Id         *string                     `json:"id,omitempty" xml:"id,omitempty"`
	Event      *string                     `json:"event,omitempty" xml:"event,omitempty"`
	Body       *AssetAnswerSSEResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AssetAnswerSSEResponse) String() string {
	return dara.Prettify(s)
}

func (s AssetAnswerSSEResponse) GoString() string {
	return s.String()
}

func (s *AssetAnswerSSEResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AssetAnswerSSEResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AssetAnswerSSEResponse) GetId() *string {
	return s.Id
}

func (s *AssetAnswerSSEResponse) GetEvent() *string {
	return s.Event
}

func (s *AssetAnswerSSEResponse) GetBody() *AssetAnswerSSEResponseBody {
	return s.Body
}

func (s *AssetAnswerSSEResponse) SetHeaders(v map[string]*string) *AssetAnswerSSEResponse {
	s.Headers = v
	return s
}

func (s *AssetAnswerSSEResponse) SetStatusCode(v int32) *AssetAnswerSSEResponse {
	s.StatusCode = &v
	return s
}

func (s *AssetAnswerSSEResponse) SetId(v string) *AssetAnswerSSEResponse {
	s.Id = &v
	return s
}

func (s *AssetAnswerSSEResponse) SetEvent(v string) *AssetAnswerSSEResponse {
	s.Event = &v
	return s
}

func (s *AssetAnswerSSEResponse) SetBody(v *AssetAnswerSSEResponseBody) *AssetAnswerSSEResponse {
	s.Body = v
	return s
}

func (s *AssetAnswerSSEResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
