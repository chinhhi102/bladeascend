package game

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"bladeascend/server/internal/config"
)

// Hồi chiêu và lượt tích trong `config/game.json` phải khớp BẢNG §6.3 CỦA SPEC.
//
// ── Vì sao cần bài này, dù đã có `TestSkillCooldownTableAndTien` ─────────────────────────
//
// Bài kia chép tay bảng spec vào một `map` trong test. Chép tay thì nó chỉ gác được tới lần
// spec đổi tiếp theo — và đúng chuyện đó đã xảy ra: spec v6.56 đổi Sư Phụ Mì thành "tích 2
// lượt", `config/game.json` vẫn để `[35, 1]`, và bài test kia đi khoá đúng con số sai suốt
// từ đó. Chủ dự án phải tự hỏi "sửa chưa?" mới lộ ra (30/11).
//
// Bài này đọc THẲNG bảng trong `docs/_raw/GAME_SPEC.md`, nên spec đổi là nó đỏ ngay. Đó là
// cách duy nhất để con số trong config không trôi khỏi spec trong im lặng.
//
// Không đọc được bảng thì cũng ĐỎ, kèm lời nhắc sửa chính bài test này: một cổng gác tự tắt
// khi không hiểu dữ liệu vào thì tệ hơn là không có cổng.
func TestSkillCooldownsMatchSpecTable(t *testing.T) {
	// Tên hiển thị trong spec ↔ khoá nhân vật trong config. Đây là thứ DUY NHẤT chép tay ở
	// đây, và nó gần như không đổi; mọi CON SỐ đều đọc từ spec.
	names := map[string]string{
		"a_hon": "A Hớn Bánh Bao", "ba_tam_loa": "Bà Tám Loa", "ong_ba_vong": "Ông Ba Võng",
		"dai_ca_dep": "Đại Ca Dép Tổ Ong", "map_tra_sua": "Thằng Mập Trà Sữa",
		"co_ba_ganh": "Cô Ba Gánh Hàng", "su_phu_mi": "Sư Phụ Mì Gói", "be_ti": "Bé Tí Cơ Bắp",
		"shipper": "Anh Shipper Tia Chớp", "cu_rua": "Cụ Rùa Thiền",
	}
	specPath := config.FindRepoFile("docs/_raw/GAME_SPEC.md")
	raw, err := os.ReadFile(specPath)
	if err != nil {
		t.Skipf("không mở được spec (%v) — bài này chỉ chạy trong repo", err)
	}
	cfg := config.MustLoadDefault()
	// Dòng bảng §6.3 kết thúc bằng "… | <hồi>s | <tích> |".
	tail := regexp.MustCompile(`\|\s*([0-9.]+)s\s*\|\s*([0-9]+)\s*\|\s*$`)

	for key, cd := range cfg.Skills.Cooldowns {
		name, ok := names[key]
		if !ok {
			t.Errorf("%s: chưa có tên hiển thị trong bài test — thêm vào `names` rồi chạy lại", key)
			continue
		}
		var row string
		for _, line := range strings.Split(string(raw), "\n") {
			// Dòng bảng kỹ năng: có tên nhân vật, có cột, và kết thúc bằng hai số.
			if strings.Contains(line, "| "+name+" |") && tail.MatchString(line) {
				row = line
				break
			}
		}
		if row == "" {
			t.Errorf("%s (%s): không tìm thấy dòng bảng §6.3 trong spec — spec đổi định dạng hay đổi tên thì sửa bài test này", key, name)
			continue
		}
		m := tail.FindStringSubmatch(row)
		wantSecs, _ := strconv.ParseFloat(m[1], 64)
		wantMax, _ := strconv.Atoi(m[2])
		if cd[0] != wantSecs || int(cd[1]) != wantMax {
			t.Errorf("%s: config [%.0f, %.0f] ≠ spec §6.3 [%.0f, %d] — sửa config cho khớp spec (hoặc hỏi chủ dự án nếu spec sai)",
				key, cd[0], cd[1], wantSecs, wantMax)
		}
	}
	// Mọi nhân vật trong config phải có dòng trong bảng — thêm nhân vật mà quên bảng thì
	// không ai biết hồi chiêu của nó đáng ra là bao nhiêu.
	for _, key := range cfg.Characters {
		if _, ok := cfg.Skills.Cooldowns[key]; !ok {
			t.Errorf("%s: có trong `characters` mà không có hồi chiêu trong config", key)
		}
	}
}
