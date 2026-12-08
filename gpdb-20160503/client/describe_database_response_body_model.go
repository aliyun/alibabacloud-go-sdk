// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDatabaseResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessPrivilege(v string) *DescribeDatabaseResponseBody
	GetAccessPrivilege() *string
	SetCharacterSetName(v string) *DescribeDatabaseResponseBody
	GetCharacterSetName() *string
	SetCollate(v string) *DescribeDatabaseResponseBody
	GetCollate() *string
	SetConnLimit(v string) *DescribeDatabaseResponseBody
	GetConnLimit() *string
	SetCtype(v string) *DescribeDatabaseResponseBody
	GetCtype() *string
	SetDBInstanceId(v string) *DescribeDatabaseResponseBody
	GetDBInstanceId() *string
	SetDatabaseName(v string) *DescribeDatabaseResponseBody
	GetDatabaseName() *string
	SetDescription(v string) *DescribeDatabaseResponseBody
	GetDescription() *string
	SetOwner(v string) *DescribeDatabaseResponseBody
	GetOwner() *string
	SetRequestId(v string) *DescribeDatabaseResponseBody
	GetRequestId() *string
	SetSize(v string) *DescribeDatabaseResponseBody
	GetSize() *string
	SetTableSpace(v string) *DescribeDatabaseResponseBody
	GetTableSpace() *string
}

type DescribeDatabaseResponseBody struct {
	// The access control information.
	//
	// example:
	//
	// =Tc/test_001\ntest_001=CTc/test_001
	AccessPrivilege *string `json:"AccessPrivilege,omitempty" xml:"AccessPrivilege,omitempty"`
	// The character set.
	//
	// For the valid values, refer to the References at https://www.postgresql.org/docs/current/multibyte.html.
	//
	// example:
	//
	// UTF8
	CharacterSetName *string `json:"CharacterSetName,omitempty" xml:"CharacterSetName,omitempty"`
	// The locale setting of the database, which specifies the string comparison and sorting rules.
	//
	// >
	//
	// > - The locale must be compatible with the character set specified by the CharacterSetName parameter.
	//
	// > - Valid values: You can run the SELECT DISTINCT collname FROM pg_collation; command to query the valid values. If this parameter is not specified, the default value is en_US.utf8.
	//
	// example:
	//
	// en_US.utf8
	Collate *string `json:"Collate,omitempty" xml:"Collate,omitempty"`
	// The maximum number of concurrent connections. A value of -1 indicates no limit.
	//
	// example:
	//
	// -1
	ConnLimit *string `json:"ConnLimit,omitempty" xml:"ConnLimit,omitempty"`
	// The locale setting of the database, which specifies the character classification and case conversion rules.
	//
	// >
	//
	// > - The locale must be compatible with the character set specified by the CharacterSetName parameter.
	//
	// > - You can run the SELECT DISTINCT collctype FROM pg_collation; command to query the valid values. If this parameter is not specified, the default value is en_US.utf8.
	//
	// example:
	//
	// en_US.utf8
	Ctype *string `json:"Ctype,omitempty" xml:"Ctype,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// gp-xxxxxxxxx
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The name of the database.
	//
	// - It can contain only letters, digits, and underscores (_).
	//
	// - It must start with a letter.
	//
	// - It cannot exceed 63 characters in length.
	//
	// example:
	//
	// test01
	DatabaseName *string `json:"DatabaseName,omitempty" xml:"DatabaseName,omitempty"`
	// The description of the database.
	//
	// example:
	//
	// A user management database storing customer profiles.
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The owner of the database.
	//
	// - It can contain only lowercase letters, digits, and underscores (_).
	//
	// - It must start with a lowercase letter and end with a lowercase letter or a digit.
	//
	// - It cannot start with gp.
	//
	// - It must be 2 to 16 characters in length.
	//
	// example:
	//
	// testadb
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The request ID.
	//
	// example:
	//
	// ABB39CC3-4488-4857-905D-2E4A051D0521
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The size of the database.
	//
	// example:
	//
	// 2000 MB
	Size *string `json:"Size,omitempty" xml:"Size,omitempty"`
	// The tablespace of the database.
	//
	// example:
	//
	// pg_default
	TableSpace *string `json:"TableSpace,omitempty" xml:"TableSpace,omitempty"`
}

func (s DescribeDatabaseResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDatabaseResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDatabaseResponseBody) GetAccessPrivilege() *string {
	return s.AccessPrivilege
}

func (s *DescribeDatabaseResponseBody) GetCharacterSetName() *string {
	return s.CharacterSetName
}

func (s *DescribeDatabaseResponseBody) GetCollate() *string {
	return s.Collate
}

func (s *DescribeDatabaseResponseBody) GetConnLimit() *string {
	return s.ConnLimit
}

func (s *DescribeDatabaseResponseBody) GetCtype() *string {
	return s.Ctype
}

func (s *DescribeDatabaseResponseBody) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeDatabaseResponseBody) GetDatabaseName() *string {
	return s.DatabaseName
}

func (s *DescribeDatabaseResponseBody) GetDescription() *string {
	return s.Description
}

func (s *DescribeDatabaseResponseBody) GetOwner() *string {
	return s.Owner
}

func (s *DescribeDatabaseResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDatabaseResponseBody) GetSize() *string {
	return s.Size
}

func (s *DescribeDatabaseResponseBody) GetTableSpace() *string {
	return s.TableSpace
}

func (s *DescribeDatabaseResponseBody) SetAccessPrivilege(v string) *DescribeDatabaseResponseBody {
	s.AccessPrivilege = &v
	return s
}

func (s *DescribeDatabaseResponseBody) SetCharacterSetName(v string) *DescribeDatabaseResponseBody {
	s.CharacterSetName = &v
	return s
}

func (s *DescribeDatabaseResponseBody) SetCollate(v string) *DescribeDatabaseResponseBody {
	s.Collate = &v
	return s
}

func (s *DescribeDatabaseResponseBody) SetConnLimit(v string) *DescribeDatabaseResponseBody {
	s.ConnLimit = &v
	return s
}

func (s *DescribeDatabaseResponseBody) SetCtype(v string) *DescribeDatabaseResponseBody {
	s.Ctype = &v
	return s
}

func (s *DescribeDatabaseResponseBody) SetDBInstanceId(v string) *DescribeDatabaseResponseBody {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeDatabaseResponseBody) SetDatabaseName(v string) *DescribeDatabaseResponseBody {
	s.DatabaseName = &v
	return s
}

func (s *DescribeDatabaseResponseBody) SetDescription(v string) *DescribeDatabaseResponseBody {
	s.Description = &v
	return s
}

func (s *DescribeDatabaseResponseBody) SetOwner(v string) *DescribeDatabaseResponseBody {
	s.Owner = &v
	return s
}

func (s *DescribeDatabaseResponseBody) SetRequestId(v string) *DescribeDatabaseResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDatabaseResponseBody) SetSize(v string) *DescribeDatabaseResponseBody {
	s.Size = &v
	return s
}

func (s *DescribeDatabaseResponseBody) SetTableSpace(v string) *DescribeDatabaseResponseBody {
	s.TableSpace = &v
	return s
}

func (s *DescribeDatabaseResponseBody) Validate() error {
	return dara.Validate(s)
}
