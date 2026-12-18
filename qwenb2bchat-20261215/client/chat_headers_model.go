// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChatHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *ChatHeaders
	GetCommonHeaders() map[string]*string
	SetAccept(v string) *ChatHeaders
	GetAccept() *string
}

type ChatHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// 可选。完整 JSON 使用 application/json，流式响应使用 text/event-stream。建议同时显式填写 params.responseStreaming。
	//
	// example:
	//
	// application/json
	Accept *string `json:"Accept,omitempty" xml:"Accept,omitempty"`
}

func (s ChatHeaders) String() string {
	return dara.Prettify(s)
}

func (s ChatHeaders) GoString() string {
	return s.String()
}

func (s *ChatHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *ChatHeaders) GetAccept() *string {
	return s.Accept
}

func (s *ChatHeaders) SetCommonHeaders(v map[string]*string) *ChatHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ChatHeaders) SetAccept(v string) *ChatHeaders {
	s.Accept = &v
	return s
}

func (s *ChatHeaders) Validate() error {
	return dara.Validate(s)
}
