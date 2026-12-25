// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadControlHintText interface {
	dara.Model
	String() string
	GoString() string
	SetAlertContent(v string) *DownloadControlHintText
	GetAlertContent() *string
	SetAlertTitle(v string) *DownloadControlHintText
	GetAlertTitle() *string
}

type DownloadControlHintText struct {
	AlertContent *string `json:"AlertContent,omitempty" xml:"AlertContent,omitempty"`
	AlertTitle   *string `json:"AlertTitle,omitempty" xml:"AlertTitle,omitempty"`
}

func (s DownloadControlHintText) String() string {
	return dara.Prettify(s)
}

func (s DownloadControlHintText) GoString() string {
	return s.String()
}

func (s *DownloadControlHintText) GetAlertContent() *string {
	return s.AlertContent
}

func (s *DownloadControlHintText) GetAlertTitle() *string {
	return s.AlertTitle
}

func (s *DownloadControlHintText) SetAlertContent(v string) *DownloadControlHintText {
	s.AlertContent = &v
	return s
}

func (s *DownloadControlHintText) SetAlertTitle(v string) *DownloadControlHintText {
	s.AlertTitle = &v
	return s
}

func (s *DownloadControlHintText) Validate() error {
	return dara.Validate(s)
}
