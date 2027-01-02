package patch

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

func TestSettingsResource(t *testing.T) {
	var data bytes.Buffer
	add := func(id uint64, value string) {
		binary.Write(&data, binary.BigEndian, id)
		binary.Write(&data, binary.BigEndian, uint32(len(value)))
		data.WriteString(value)
	}
	add(17607111715072197239, "3.29.1.0")
	add(30, "/qml/common/SelectionContextualMenu.qml")
	add(40, "/qml/device/view/documentview/DocumentView.qml")
	add(50, "/qml/other/Settings.qml")
	for count := 0; count < 3; count++ {
		result, err := Build(data.Bytes(), "3.29.1.0", "__REMATH_WRITER__", "reMath 4.3.0")
		if err != nil {
			t.Fatal(err)
		}
		for _, token := range []string{"AFFECT [[51]]", "reMathSidebar", "reMathNextDocument", "reMathSettings", "AFFECT [[52]]", "reMathWatchHandle", "reMathWatchToggle"} {
			if strings.Contains(result, token) != (count == 1) {
				t.Fatalf("%d resource(s), unexpected presence of %s", count, token)
			}
		}
		if strings.Contains(result, "__REMATH_") {
			t.Fatal("unresolved template")
		}
		add(51, "/qml/device/view/settings/Settings.qml")
		add(52, "/qt/qml/xofm/modules/settings/qml/QuickSettingsWindow.qml")
	}
}
