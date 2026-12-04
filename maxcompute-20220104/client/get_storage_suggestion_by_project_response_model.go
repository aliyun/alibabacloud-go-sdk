// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionByProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetStorageSuggestionByProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetStorageSuggestionByProjectResponse
	GetStatusCode() *int32
	SetBody(v *GetStorageSuggestionByProjectResponseBody) *GetStorageSuggestionByProjectResponse
	GetBody() *GetStorageSuggestionByProjectResponseBody
}

type GetStorageSuggestionByProjectResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetStorageSuggestionByProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetStorageSuggestionByProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionByProjectResponse) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionByProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetStorageSuggestionByProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetStorageSuggestionByProjectResponse) GetBody() *GetStorageSuggestionByProjectResponseBody {
	return s.Body
}

func (s *GetStorageSuggestionByProjectResponse) SetHeaders(v map[string]*string) *GetStorageSuggestionByProjectResponse {
	s.Headers = v
	return s
}

func (s *GetStorageSuggestionByProjectResponse) SetStatusCode(v int32) *GetStorageSuggestionByProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponse) SetBody(v *GetStorageSuggestionByProjectResponseBody) *GetStorageSuggestionByProjectResponse {
	s.Body = v
	return s
}

func (s *GetStorageSuggestionByProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
