package patch

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

//go:embed settings.qmlpart
var settingsPatch string

//go:embed next.qmlpart
var nextDocument string

//go:embed quick.qmlpart
var quickPatch string

//go:embed watch.qmlpart
var watchHandle string

func Build(data []byte, version, menu, worker string) (string, error) {
	bad := errors.New("Missing, stale or ambiguous menu table. Rebuild the XOVI hashtab on this firmware.")
	if !regexp.MustCompile(`^3\.29(\.[0-9]+)+$`).MatchString(version) {
		return "", errors.New("Only firmware 3.29.x is supported")
	}
	var key uint64
	var docs, settings, quick []uint64
	versions, paths := 0, 0
	for len(data) > 0 {
		if len(data) < 12 {
			return "", bad
		}
		k := binary.BigEndian.Uint64(data)
		n := int(binary.BigEndian.Uint32(data[8:]))
		data = data[12:]
		if n < 0 || n > len(data) {
			return "", bad
		}
		v := string(data[:n])
		data = data[n:]
		if k == 17607111715072197239 {
			versions++
			if v != version {
				return "", bad
			}
		}
		if v == "/qt/qml/xofm/modules/settings/qml/QuickSettingsWindow.qml" {
			quick = append(quick, k)
		}
		if v == "/qml/device/view/settings/Settings.qml" {
			settings = append(settings, k)
		}
		if strings.HasPrefix(v, "/") && strings.HasSuffix(v, "/DocumentView.qml") {
			docs = append(docs, k)
		}
		if strings.HasPrefix(v, "/") && strings.HasSuffix(v, "/SelectionContextualMenu.qml") {
			paths++
			key = k
		}
	}
	if versions != 1 || paths != 1 {
		return "", bad
	}
	extra := ""
	if len(docs) == 1 {
		arrival, panel := "", ""
		label := regexp.MustCompile(`reMath [0-9]+[.][0-9]+[.][0-9]+`).FindString(worker)
		if len(settings) == 1 && label != "" {
			panel = strings.NewReplacer("__SETTINGS_KEY__", strconv.FormatUint(settings[0], 10), "__REMATH_VERSION__", label).Replace(settingsPatch)
			arrival = nextDocument
		}
		if len(quick) == 1 && label != "" {
			arrival += watchHandle
			panel += strings.ReplaceAll(quickPatch, "__QUICK_KEY__", strconv.FormatUint(quick[0], 10))
		}
		extra = fmt.Sprintf(`AFFECT [[%d]]
    TRAVERSE ?#root
        LOCATE AFTER ALL
        INSERT {
%s
            function reMathCreateWriter(document) {
                return Qt.createQmlObject(%s, document, "reMathWriter.qml")
            }
        }
    END TRAVERSE
END AFFECT
`, docs[0], arrival, strconv.Quote(worker)) + panel
	}
	return fmt.Sprintf(`VERSION "%s"
AFFECT [[%d]]
    IMPORT net.asivery.CommandExecutor 1.0
    TRAVERSE ?#root
        LOCATE AFTER ALL
        INSERT {
%s
        }
    END TRAVERSE
END AFFECT
`, version, key, strings.Replace(menu, "__REMATH_WRITER__", strconv.Quote(worker), 1)) + extra, nil
}
