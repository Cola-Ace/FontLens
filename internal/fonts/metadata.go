package fonts

import (
	"encoding/binary"
	"fmt"
	"strings"
	"time"

	"fontlens/internal/localize"
	"github.com/go-text/typesetting/font/opentype"
)

type Property struct {
	Group string
	Name  localize.Text
	Value localize.Text
}

func readProperties(loader *opentype.Loader) []Property {
	var result []Property
	add := func(group, chinese, english string, value any) {
		text, translated := value.(localize.Text)
		if !translated {
			text.English = fmt.Sprint(value)
		}
		result = append(result, Property{Group: group, Name: localize.Text{Chinese: chinese, English: english}, Value: text})
	}
	shortTable := localize.Text{Chinese: "解析失败：表长度不足", English: "Could not parse table: insufficient data"}
	if data, err := loader.RawTable(opentype.MustNewTag("head")); err == nil {
		if len(data) < 54 {
			add("head", "状态", "Status", shortTable)
		} else {
			add("head", "版本", "Version", fmt.Sprintf("%d.%d", binary.BigEndian.Uint16(data[0:2]), binary.BigEndian.Uint16(data[2:4])))
			add("head", "", "fontRevision", float32(int32(binary.BigEndian.Uint32(data[4:8])))/65536)
			add("head", "", "checksumAdjustment", fmt.Sprintf("0x%08X", binary.BigEndian.Uint32(data[8:12])))
			add("head", "", "flags", fmt.Sprintf("0x%04X", binary.BigEndian.Uint16(data[16:18])))
			add("head", "每 em 设计单位", "Units per em", binary.BigEndian.Uint16(data[18:20]))
			add("head", "创建时间（字体声明）", "Creation time (font metadata)", macTime(data[20:28]))
			add("head", "修改时间（字体声明）", "Modification time (font metadata)", macTime(data[28:36]))
			add("head", "边界框", "Bounding box", fmt.Sprintf("%d, %d, %d, %d", int16(binary.BigEndian.Uint16(data[36:38])), int16(binary.BigEndian.Uint16(data[38:40])), int16(binary.BigEndian.Uint16(data[40:42])), int16(binary.BigEndian.Uint16(data[42:44]))))
			add("head", "", "macStyle", fmt.Sprintf("0x%04X", binary.BigEndian.Uint16(data[44:46])))
			add("head", "loca 格式", "loca format", int16(binary.BigEndian.Uint16(data[50:52])))
		}
	}
	if data, err := loader.RawTable(opentype.MustNewTag("OS/2")); err == nil {
		if len(data) < 78 {
			add("OS/2", "状态", "Status", shortTable)
		} else {
			add("OS/2", "版本", "Version", binary.BigEndian.Uint16(data[0:2]))
			add("OS/2", "平均字宽", "Average character width", int16(binary.BigEndian.Uint16(data[2:4])))
			add("OS/2", "字重等级", "Weight class", binary.BigEndian.Uint16(data[4:6]))
			add("OS/2", "字宽等级", "Width class", binary.BigEndian.Uint16(data[6:8]))
			rights := binary.BigEndian.Uint16(data[8:10])
			add("OS/2", "嵌入权限 fsType", "Embedding permissions (fsType)", embeddingRights(rights))
			add("OS/2", "下标 xSize / ySize / xOffset / yOffset", "Subscript xSize / ySize / xOffset / yOffset", fmt.Sprintf("%d / %d / %d / %d", int16(binary.BigEndian.Uint16(data[10:12])), int16(binary.BigEndian.Uint16(data[12:14])), int16(binary.BigEndian.Uint16(data[14:16])), int16(binary.BigEndian.Uint16(data[16:18]))))
			add("OS/2", "上标 xSize / ySize / xOffset / yOffset", "Superscript xSize / ySize / xOffset / yOffset", fmt.Sprintf("%d / %d / %d / %d", int16(binary.BigEndian.Uint16(data[18:20])), int16(binary.BigEndian.Uint16(data[20:22])), int16(binary.BigEndian.Uint16(data[22:24])), int16(binary.BigEndian.Uint16(data[24:26]))))
			add("OS/2", "删除线粗细 / 位置", "Strikeout size / position", fmt.Sprintf("%d / %d", int16(binary.BigEndian.Uint16(data[26:28])), int16(binary.BigEndian.Uint16(data[28:30]))))
			add("OS/2", "", "IBM family class", fmt.Sprintf("0x%04X", binary.BigEndian.Uint16(data[30:32])))
			add("OS/2", "", "PANOSE", fmt.Sprintf("% X", data[32:42]))
			add("OS/2", "声明 Unicode 范围", "Declared Unicode ranges", fmt.Sprintf("% X", data[42:58]))
			add("OS/2", "厂商 ID", "Vendor ID", string(data[58:62]))
			add("OS/2", "", "fsSelection", fmt.Sprintf("0x%04X", binary.BigEndian.Uint16(data[62:64])))
			add("OS/2", "首字符索引", "First character index", binary.BigEndian.Uint16(data[64:66]))
			add("OS/2", "末字符索引", "Last character index", binary.BigEndian.Uint16(data[66:68]))
			add("OS/2", "", "Typo ascender / descender / line gap", fmt.Sprintf("%d / %d / %d", int16(binary.BigEndian.Uint16(data[68:70])), int16(binary.BigEndian.Uint16(data[70:72])), int16(binary.BigEndian.Uint16(data[72:74]))))
			add("OS/2", "", "Win ascent / descent", fmt.Sprintf("%d / %d", binary.BigEndian.Uint16(data[74:76]), binary.BigEndian.Uint16(data[76:78])))
			if len(data) >= 86 {
				add("OS/2", "声明代码页范围", "Declared code page ranges", fmt.Sprintf("% X", data[78:86]))
			}
			if len(data) >= 90 {
				add("OS/2", "", "x-height / cap height", fmt.Sprintf("%d / %d", int16(binary.BigEndian.Uint16(data[86:88])), int16(binary.BigEndian.Uint16(data[88:90]))))
			}
		}
	}
	for _, tag := range []string{"hhea", "vhea"} {
		if data, err := loader.RawTable(opentype.MustNewTag(tag)); err == nil {
			if len(data) < 36 {
				add(tag, "状态", "Status", shortTable)
			} else {
				add(tag, "", "ascender / descender / line gap", fmt.Sprintf("%d / %d / %d", int16(binary.BigEndian.Uint16(data[4:6])), int16(binary.BigEndian.Uint16(data[6:8])), int16(binary.BigEndian.Uint16(data[8:10]))))
				add(tag, "最大 advance", "Maximum advance", binary.BigEndian.Uint16(data[10:12]))
				add(tag, "最小前侧 / 后侧 bearing", "Minimum leading / trailing side bearing", fmt.Sprintf("%d / %d", int16(binary.BigEndian.Uint16(data[12:14])), int16(binary.BigEndian.Uint16(data[14:16]))))
				add(tag, "最大 extent", "Maximum extent", int16(binary.BigEndian.Uint16(data[16:18])))
				add(tag, "", "caret slope rise / run", fmt.Sprintf("%d / %d", int16(binary.BigEndian.Uint16(data[18:20])), int16(binary.BigEndian.Uint16(data[20:22]))))
				add(tag, "长度量记录数", "Long metrics record count", binary.BigEndian.Uint16(data[34:36]))
			}
		}
	}
	if data, err := loader.RawTable(opentype.MustNewTag("post")); err == nil {
		if len(data) < 16 {
			add("post", "状态", "Status", shortTable)
		} else {
			add("post", "斜体角度", "Italic angle", float32(int32(binary.BigEndian.Uint32(data[4:8])))/65536)
			add("post", "版本", "Version", fmt.Sprintf("0x%08X", binary.BigEndian.Uint32(data[0:4])))
			add("post", "下划线位置 / 厚度", "Underline position / thickness", fmt.Sprintf("%d / %d", int16(binary.BigEndian.Uint16(data[8:10])), int16(binary.BigEndian.Uint16(data[10:12]))))
			fixedPitch := localize.Text{Chinese: "否", English: "No"}
			if binary.BigEndian.Uint32(data[12:16]) != 0 {
				fixedPitch = localize.Text{Chinese: "是", English: "Yes"}
			}
			add("post", "等宽标志", "Fixed pitch", fixedPitch)
		}
	}
	return result
}

func macTime(data []byte) localize.Text {
	seconds := binary.BigEndian.Uint64(data)
	if seconds == 0 || seconds > 1<<63-1 {
		return localize.Text{Chinese: "未提供", English: "Unavailable"}
	}
	return localize.Text{English: time.Unix(int64(seconds)-2082844800, 0).UTC().Format("2006-01-02 15:04:05 UTC")}
}

func embeddingRights(value uint16) localize.Text {
	if value == 0 {
		return localize.Text{Chinese: "0x0000 · 可安装嵌入", English: "0x0000 · Installable embedding"}
	}
	var chinese, english []string
	for _, rule := range []struct {
		bit     uint16
		chinese string
		english string
	}{{2, "受限许可", "Restricted license"}, {4, "仅预览与打印", "Preview and print"}, {8, "可编辑", "Editable"}, {0x0100, "禁止子集", "No subsetting"}, {0x0200, "仅位图", "Bitmap embedding only"}} {
		if value&rule.bit != 0 {
			chinese = append(chinese, rule.chinese)
			english = append(english, rule.english)
		}
	}
	if len(english) == 0 {
		chinese = append(chinese, "未定义标志")
		english = append(english, "Undefined flags")
	}
	return localize.Text{
		Chinese: fmt.Sprintf("0x%04X · %s", value, strings.Join(chinese, "、")),
		English: fmt.Sprintf("0x%04X · %s", value, strings.Join(english, ", ")),
	}
}
