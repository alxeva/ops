package entity

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// IDList 是以 JSON 数组文本（如 [1,2]）存库的 ID 列表。
type IDList []uint64

// Scan 实现 sql.Scanner，兼容驱动返回的 []byte / string / NULL。
func (l *IDList) Scan(v interface{}) error {
	var b []byte
	switch x := v.(type) {
	case nil:
		*l = nil
		return nil
	case []byte:
		b = x
	case string:
		b = []byte(x)
	default:
		return fmt.Errorf("IDList: 不支持的类型 %T", v)
	}
	if len(b) == 0 {
		*l = nil
		return nil
	}
	var ids []uint64
	if err := json.Unmarshal(b, &ids); err != nil {
		return err
	}
	*l = ids
	return nil
}

// Value 实现 driver.Valuer，以 JSON 数组文本入库。
func (l IDList) Value() (driver.Value, error) {
	if len(l) == 0 {
		return "[]", nil
	}
	b, err := json.Marshal([]uint64(l))
	return string(b), err
}

// Contains 判断 ID 是否在列表中。
func (l IDList) Contains(id uint64) bool {
	for _, v := range l {
		if v == id {
			return true
		}
	}
	return false
}

// Equal 判断两个 ID 列表是否元素完全一致（不要求顺序）。
func (l IDList) Equal(other IDList) bool {
	if len(l) != len(other) {
		return false
	}
	set := make(map[uint64]bool, len(l))
	for _, v := range l {
		set[v] = true
	}
	for _, v := range other {
		if !set[v] {
			return false
		}
	}
	return true
}

// CodeList 是以 JSON 数组文本（如 ["prod"]）存库的字符串列表。
type CodeList []string

// Scan 实现 sql.Scanner。
func (l *CodeList) Scan(v interface{}) error {
	var b []byte
	switch x := v.(type) {
	case nil:
		*l = nil
		return nil
	case []byte:
		b = x
	case string:
		b = []byte(x)
	default:
		return fmt.Errorf("CodeList: 不支持的类型 %T", v)
	}
	if len(b) == 0 {
		*l = nil
		return nil
	}
	var codes []string
	if err := json.Unmarshal(b, &codes); err != nil {
		return err
	}
	*l = codes
	return nil
}

// Value 实现 driver.Valuer，以 JSON 数组文本入库。
func (l CodeList) Value() (driver.Value, error) {
	if len(l) == 0 {
		return "[]", nil
	}
	b, err := json.Marshal([]string(l))
	return string(b), err
}

// Contains 判断编码是否在列表中。
func (l CodeList) Contains(code string) bool {
	for _, v := range l {
		if v == code {
			return true
		}
	}
	return false
}
