// This file is wrapping away the go-ini v1 vs v2 types; without forcing us to create a major, breaking changes release.

package editorconfig

import (
	"gopkg.in/ini.v1"
	iniv2 "unknwon.dev/ini/v2"
)

type iniFile interface {
	Section(name string) iniSection
}

type iniFileV1 struct {
	*ini.File
}

func (i iniFileV1) Section(name string) iniSection { //nolint:ireturn
	return iniSectionV1{i.File.Section(name)}
}

type iniFileV2 struct {
	*iniv2.File
}

func (i iniFileV2) Section(name string) iniSection { //nolint:ireturn
	return iniSectionV2{i.File.Section(name)}
}

type iniSection interface {
	NewKey(name string, val string) (iniKey, error)
}

type iniSectionV1 struct {
	*ini.Section
}

func (s iniSectionV1) NewKey(name, val string) (iniKey, error) { //nolint:ireturn
	k, err := s.Section.NewKey(name, val)

	return iniKeyV1{k}, err //nolint:wrapcheck
}

type iniSectionV2 struct {
	*iniv2.Section
}

func (s iniSectionV2) NewKey(name, val string) (iniKey, error) { //nolint:ireturn
	k, err := s.Section.NewKey(name, val)

	return iniKeyV2{k}, err //nolint:wrapcheck
}

type iniKey any

type iniKeyV1 struct {
	*ini.Key
}

type iniKeyV2 struct {
	*iniv2.Key
}
