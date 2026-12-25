// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadControlMatchExpressionCondition interface {
	dara.Model
	String() string
	GoString() string
	SetEleId(v string) *DownloadControlMatchExpressionCondition
	GetEleId() *string
	SetEleItemNo(v string) *DownloadControlMatchExpressionCondition
	GetEleItemNo() *string
	SetEleName(v string) *DownloadControlMatchExpressionCondition
	GetEleName() *string
	SetKey(v string) *DownloadControlMatchExpressionCondition
	GetKey() *string
	SetOperate(v string) *DownloadControlMatchExpressionCondition
	GetOperate() *string
	SetValStr(v string) *DownloadControlMatchExpressionCondition
	GetValStr() *string
	SetValType(v string) *DownloadControlMatchExpressionCondition
	GetValType() *string
}

type DownloadControlMatchExpressionCondition struct {
	EleId     *string `json:"EleId,omitempty" xml:"EleId,omitempty"`
	EleItemNo *string `json:"EleItemNo,omitempty" xml:"EleItemNo,omitempty"`
	EleName   *string `json:"EleName,omitempty" xml:"EleName,omitempty"`
	Key       *string `json:"Key,omitempty" xml:"Key,omitempty"`
	Operate   *string `json:"Operate,omitempty" xml:"Operate,omitempty"`
	ValStr    *string `json:"ValStr,omitempty" xml:"ValStr,omitempty"`
	ValType   *string `json:"ValType,omitempty" xml:"ValType,omitempty"`
}

func (s DownloadControlMatchExpressionCondition) String() string {
	return dara.Prettify(s)
}

func (s DownloadControlMatchExpressionCondition) GoString() string {
	return s.String()
}

func (s *DownloadControlMatchExpressionCondition) GetEleId() *string {
	return s.EleId
}

func (s *DownloadControlMatchExpressionCondition) GetEleItemNo() *string {
	return s.EleItemNo
}

func (s *DownloadControlMatchExpressionCondition) GetEleName() *string {
	return s.EleName
}

func (s *DownloadControlMatchExpressionCondition) GetKey() *string {
	return s.Key
}

func (s *DownloadControlMatchExpressionCondition) GetOperate() *string {
	return s.Operate
}

func (s *DownloadControlMatchExpressionCondition) GetValStr() *string {
	return s.ValStr
}

func (s *DownloadControlMatchExpressionCondition) GetValType() *string {
	return s.ValType
}

func (s *DownloadControlMatchExpressionCondition) SetEleId(v string) *DownloadControlMatchExpressionCondition {
	s.EleId = &v
	return s
}

func (s *DownloadControlMatchExpressionCondition) SetEleItemNo(v string) *DownloadControlMatchExpressionCondition {
	s.EleItemNo = &v
	return s
}

func (s *DownloadControlMatchExpressionCondition) SetEleName(v string) *DownloadControlMatchExpressionCondition {
	s.EleName = &v
	return s
}

func (s *DownloadControlMatchExpressionCondition) SetKey(v string) *DownloadControlMatchExpressionCondition {
	s.Key = &v
	return s
}

func (s *DownloadControlMatchExpressionCondition) SetOperate(v string) *DownloadControlMatchExpressionCondition {
	s.Operate = &v
	return s
}

func (s *DownloadControlMatchExpressionCondition) SetValStr(v string) *DownloadControlMatchExpressionCondition {
	s.ValStr = &v
	return s
}

func (s *DownloadControlMatchExpressionCondition) SetValType(v string) *DownloadControlMatchExpressionCondition {
	s.ValType = &v
	return s
}

func (s *DownloadControlMatchExpressionCondition) Validate() error {
	return dara.Validate(s)
}
