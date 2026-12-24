// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAutoPassPolicy interface {
	dara.Model
	String() string
	GoString() string
	SetCommandPrefix(v []*string) *AutoPassPolicy
	GetCommandPrefix() []*string
	SetFullCommand(v string) *AutoPassPolicy
	GetFullCommand() *string
	SetVersion(v string) *AutoPassPolicy
	GetVersion() *string
}

type AutoPassPolicy struct {
	// 选中的命令前缀，数组必须且只能包含一个前缀；与 fullCommand 二选一。
	//
	// example:
	//
	// ["starops sls"]
	CommandPrefix []*string `json:"commandPrefix,omitempty" xml:"commandPrefix,omitempty" type:"Repeated"`
	// 精确匹配的完整命令，必须为非空命令；与 commandPrefix 二选一。
	//
	// example:
	//
	// starops tool list
	FullCommand *string `json:"fullCommand,omitempty" xml:"fullCommand,omitempty"`
	// 有效规则必须提供版本，当前为 v1.0.0。
	//
	// example:
	//
	// v1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s AutoPassPolicy) String() string {
	return dara.Prettify(s)
}

func (s AutoPassPolicy) GoString() string {
	return s.String()
}

func (s *AutoPassPolicy) GetCommandPrefix() []*string {
	return s.CommandPrefix
}

func (s *AutoPassPolicy) GetFullCommand() *string {
	return s.FullCommand
}

func (s *AutoPassPolicy) GetVersion() *string {
	return s.Version
}

func (s *AutoPassPolicy) SetCommandPrefix(v []*string) *AutoPassPolicy {
	s.CommandPrefix = v
	return s
}

func (s *AutoPassPolicy) SetFullCommand(v string) *AutoPassPolicy {
	s.FullCommand = &v
	return s
}

func (s *AutoPassPolicy) SetVersion(v string) *AutoPassPolicy {
	s.Version = &v
	return s
}

func (s *AutoPassPolicy) Validate() error {
	return dara.Validate(s)
}
