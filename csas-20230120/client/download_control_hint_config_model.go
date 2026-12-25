// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadControlHintConfig interface {
	dara.Model
	String() string
	GoString() string
	SetBlockTextEn(v *DownloadControlHintText) *DownloadControlHintConfig
	GetBlockTextEn() *DownloadControlHintText
	SetBlockTextZh(v *DownloadControlHintText) *DownloadControlHintConfig
	GetBlockTextZh() *DownloadControlHintText
}

type DownloadControlHintConfig struct {
	BlockTextEn *DownloadControlHintText `json:"BlockTextEn,omitempty" xml:"BlockTextEn,omitempty"`
	BlockTextZh *DownloadControlHintText `json:"BlockTextZh,omitempty" xml:"BlockTextZh,omitempty"`
}

func (s DownloadControlHintConfig) String() string {
	return dara.Prettify(s)
}

func (s DownloadControlHintConfig) GoString() string {
	return s.String()
}

func (s *DownloadControlHintConfig) GetBlockTextEn() *DownloadControlHintText {
	return s.BlockTextEn
}

func (s *DownloadControlHintConfig) GetBlockTextZh() *DownloadControlHintText {
	return s.BlockTextZh
}

func (s *DownloadControlHintConfig) SetBlockTextEn(v *DownloadControlHintText) *DownloadControlHintConfig {
	s.BlockTextEn = v
	return s
}

func (s *DownloadControlHintConfig) SetBlockTextZh(v *DownloadControlHintText) *DownloadControlHintConfig {
	s.BlockTextZh = v
	return s
}

func (s *DownloadControlHintConfig) Validate() error {
	if s.BlockTextEn != nil {
		if err := s.BlockTextEn.Validate(); err != nil {
			return err
		}
	}
	if s.BlockTextZh != nil {
		if err := s.BlockTextZh.Validate(); err != nil {
			return err
		}
	}
	return nil
}
