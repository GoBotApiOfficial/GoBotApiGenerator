package sub_build

import (
	"BotApiCompiler/api_builder/component"
	"BotApiCompiler/api_builder/utils"
	"BotApiCompiler/api_grabber/types"
	"BotApiCompiler/consts"
	"fmt"
	"sort"
	"strings"
)

func BuildCheck(builder *component.Context, isMethod bool, sendChildTypes map[string]types.FieldTL) {
	fieldNames := make([]string, 0, len(sendChildTypes))
	for fieldName := range sendChildTypes {
		fieldNames = append(fieldNames, fieldName)
	}
	sort.Strings(fieldNames)
	for _, fieldName := range fieldNames {
		fieldTypes := sendChildTypes[fieldName]
		genericNameTmp := utils.FixGeneric(false, fieldTypes.Name, fieldTypes.Types, false, false)
		arrayCounts := strings.Count(genericNameTmp, "[]")
		entityName := fmt.Sprintf("entity.%s", utils.PrettifyField(fieldName))
		for i := 0; i < arrayCounts; i++ {
			builder.AddFor(fmt.Sprintf("_, x%d := range %s", i, entityName))
			entityName = fmt.Sprintf("x%d", i)
		}
		originalEntityName := entityName
		isChatIDWithUsername := utils.IsChatIDWithUsername(fieldTypes.Name, fieldTypes.Types)
		if fieldTypes.Optional || isChatIDWithUsername {
			builder.AddIf(fmt.Sprintf("%s != nil", entityName))
			if !strings.Contains(genericNameTmp, "any") && len(fieldTypes.FullTypes) == 0 {
				entityName = fmt.Sprintf("(*%s)", entityName)
			}
		}
		builder.InitSwitch(fmt.Sprintf("%s.(type)", entityName))
		var fixedCases []string
		var listTypes []string
		if len(fieldTypes.FullTypes) > 0 {
			listTypes = fieldTypes.FullTypes
		} else {
			listTypes = fieldTypes.Types
		}
		for _, field := range listTypes {
			genericName := utils.GenericType([]string{field}, false, true)
			if isMethod {
				builder.AddImport("", fmt.Sprintf("%s/types", consts.PackageName))
				if utils.IsSimpleGeneric([]string{genericName}) {
					fixedCases = append(fixedCases, genericName)
				} else {
					fixedCases = append(fixedCases, fmt.Sprintf("*types.%s", genericName))
				}
			} else {
				fixedCases = append(fixedCases, genericName)
			}
			if genericName == "int" {
				fixedCases = append(fixedCases, "int64")
			}
		}
		builder.AddCase(false, fixedCases)
		builder.AddBreak().CloseCase()
		builder.AddDefault()
		builder.AddImport("", "fmt")
		builder.AddReturn(fmt.Sprintf("nil, fmt.Errorf(\"%s: unknown type: %%T\", %s)", fieldName, originalEntityName))
		builder.CloseCase().AddLine()
		for i := 0; i < arrayCounts; i++ {
			builder.CloseBracket()
		}
		if fieldTypes.Optional || isChatIDWithUsername {
			builder.CloseBracket()
		}
		builder.CloseBracket()
	}
}
