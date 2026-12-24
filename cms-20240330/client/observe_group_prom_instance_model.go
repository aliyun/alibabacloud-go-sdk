// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iObserveGroupPromInstance interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *ObserveGroupPromInstance
	GetId() *string
	SetKind(v string) *ObserveGroupPromInstance
	GetKind() *string
	SetRegion(v string) *ObserveGroupPromInstance
	GetRegion() *string
	SetTime(v string) *ObserveGroupPromInstance
	GetTime() *string
}

type ObserveGroupPromInstance struct {
	// Prometheus 实例 ID，如 rw-xxxxxxxxxx。
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// 实例来源：system 表示系统根据 workspace/UModel 自动识别，custom 表示用户在控制台手动选择。
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// Prometheus 实例所在地域。为空时后端按观测分组所属 workspace 地域补齐。
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// 记录写入或选择时间，格式 yyyy-MM-dd HH:mm:ss。
	Time *string `json:"time,omitempty" xml:"time,omitempty"`
}

func (s ObserveGroupPromInstance) String() string {
	return dara.Prettify(s)
}

func (s ObserveGroupPromInstance) GoString() string {
	return s.String()
}

func (s *ObserveGroupPromInstance) GetId() *string {
	return s.Id
}

func (s *ObserveGroupPromInstance) GetKind() *string {
	return s.Kind
}

func (s *ObserveGroupPromInstance) GetRegion() *string {
	return s.Region
}

func (s *ObserveGroupPromInstance) GetTime() *string {
	return s.Time
}

func (s *ObserveGroupPromInstance) SetId(v string) *ObserveGroupPromInstance {
	s.Id = &v
	return s
}

func (s *ObserveGroupPromInstance) SetKind(v string) *ObserveGroupPromInstance {
	s.Kind = &v
	return s
}

func (s *ObserveGroupPromInstance) SetRegion(v string) *ObserveGroupPromInstance {
	s.Region = &v
	return s
}

func (s *ObserveGroupPromInstance) SetTime(v string) *ObserveGroupPromInstance {
	s.Time = &v
	return s
}

func (s *ObserveGroupPromInstance) Validate() error {
	return dara.Validate(s)
}
