// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateAgentFileDownloadLinkResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GenerateAgentFileDownloadLinkResponseBodyData) *GenerateAgentFileDownloadLinkResponseBody
	GetData() *GenerateAgentFileDownloadLinkResponseBodyData
	SetRequestId(v string) *GenerateAgentFileDownloadLinkResponseBody
	GetRequestId() *string
}

type GenerateAgentFileDownloadLinkResponseBody struct {
	// The response data.
	Data *GenerateAgentFileDownloadLinkResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GenerateAgentFileDownloadLinkResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GenerateAgentFileDownloadLinkResponseBody) GoString() string {
	return s.String()
}

func (s *GenerateAgentFileDownloadLinkResponseBody) GetData() *GenerateAgentFileDownloadLinkResponseBodyData {
	return s.Data
}

func (s *GenerateAgentFileDownloadLinkResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GenerateAgentFileDownloadLinkResponseBody) SetData(v *GenerateAgentFileDownloadLinkResponseBodyData) *GenerateAgentFileDownloadLinkResponseBody {
	s.Data = v
	return s
}

func (s *GenerateAgentFileDownloadLinkResponseBody) SetRequestId(v string) *GenerateAgentFileDownloadLinkResponseBody {
	s.RequestId = &v
	return s
}

func (s *GenerateAgentFileDownloadLinkResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GenerateAgentFileDownloadLinkResponseBodyData struct {
	// The temporary download URL of the file.
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s GenerateAgentFileDownloadLinkResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GenerateAgentFileDownloadLinkResponseBodyData) GoString() string {
	return s.String()
}

func (s *GenerateAgentFileDownloadLinkResponseBodyData) GetUrl() *string {
	return s.Url
}

func (s *GenerateAgentFileDownloadLinkResponseBodyData) SetUrl(v string) *GenerateAgentFileDownloadLinkResponseBodyData {
	s.Url = &v
	return s
}

func (s *GenerateAgentFileDownloadLinkResponseBodyData) Validate() error {
	return dara.Validate(s)
}
