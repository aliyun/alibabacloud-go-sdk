// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChatSseHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *ChatSseHeaders
	GetCommonHeaders() map[string]*string
	SetAkProven(v string) *ChatSseHeaders
	GetAkProven() *string
	SetXAcsAcceptLanguage(v string) *ChatSseHeaders
	GetXAcsAcceptLanguage() *string
}

type ChatSseHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// The credential used to verify the ownership of the AccessKey (AK) identity. This parameter is automatically injected by the POP gateway during request forwarding. Callers do not need to pass this parameter.
	//
	// example:
	//
	// auto-injected-by-pop
	AkProven *string `json:"AkProven,omitempty" xml:"AkProven,omitempty"`
	// The language of the reply. Valid values: zh-CN (default, Chinese) and en (English). Language values starting with en are processed as English. Values such as zh, zh-CN, zh-Hans, and zh-SG are processed as Chinese. Other values fall back to Chinese.
	//
	// example:
	//
	// zh-CN
	XAcsAcceptLanguage *string `json:"x-acs-accept-language,omitempty" xml:"x-acs-accept-language,omitempty"`
}

func (s ChatSseHeaders) String() string {
	return dara.Prettify(s)
}

func (s ChatSseHeaders) GoString() string {
	return s.String()
}

func (s *ChatSseHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *ChatSseHeaders) GetAkProven() *string {
	return s.AkProven
}

func (s *ChatSseHeaders) GetXAcsAcceptLanguage() *string {
	return s.XAcsAcceptLanguage
}

func (s *ChatSseHeaders) SetCommonHeaders(v map[string]*string) *ChatSseHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ChatSseHeaders) SetAkProven(v string) *ChatSseHeaders {
	s.AkProven = &v
	return s
}

func (s *ChatSseHeaders) SetXAcsAcceptLanguage(v string) *ChatSseHeaders {
	s.XAcsAcceptLanguage = &v
	return s
}

func (s *ChatSseHeaders) Validate() error {
	return dara.Validate(s)
}
