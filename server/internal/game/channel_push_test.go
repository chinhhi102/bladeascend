package game

import "testing"

// Bị ĐẨY thì chiêu "phải chờ" VẪN PHÁT — Q58, chủ dự án chốt 30/11: "không có cái nào mất
// chiêu hết".
//
// Luật cũ huỷ chiêu khi người dùng dịch quá `BodyR` khỏi chỗ bấm. Nó không có trong spec:
// §6.3 cho cả ba chiêu chỉ một cách mất — **bị chém chết**. Nay bị đẩy thì chiêu nổ ở CHỖ
// MỚI (ba hàm `finish*` đều tính phạm vi từ `p.Pos` lúc kết thúc), và lượt không mất oan.
//
// ── Hai lần tôi viết bài này sai, giữ lại vì cả hai là bẫy chung của repo ────────────────
//
//  1. Dùng `step` (chỉ chạy `updateSkillState`): cú đẩy chỉ đặt `KnockVel`, người chỉ thật
//     sự dịch trong `movePlayer`. Bài "đạt" vì cú đẩy không bao giờ xảy ra.
//  2. Đo "chiêu có phát không" qua NẠN NHÂN (số kiếm địch tụt): va kiếm thường cũng mài mất
//     kiếm địch, nên bài đỏ oan dù chiêu chạy đúng.
//
// Nên bài này không có nạn nhân nào — dấu hiệu đọc thẳng từ SỰ KIỆN server phát ra.
func TestPushDoesNotCancelChannel(t *testing.T) {
	cases := []struct {
		char    string
		channel string
		huy     string
		// done: sự kiện chỉ xuất hiện khi chiêu PHÁT xong.
		done string
	}{
		{"ba_tam_loa", "loa_channel", "loa_huy", "loa_het"},
		{"ong_ba_vong", "ru_ngu_channel", "ru_ngu_huy", "trom_kiem"},
		{"su_phu_mi", "hut_mi_channel", "hut_mi_huy", "hut_mi_miss"},
	}
	for _, c := range cases {
		t.Run(c.char, func(t *testing.T) {
			g := skillGame(t)
			p := put(g, c.char, Vec{X: 3000, Y: 3000}, 10, 20)
			pusher := put(g, "be_ti", Vec{X: 1000, Y: 1000}, 10, 20)

			giveCharge(p)
			before := p.SkillCharges
			if !g.CastSkill(p) {
				t.Fatal("không dùng được kỹ năng")
			}
			// Đẩy đi XA — gấp bốn `BodyR`, tức quá hẳn ngưỡng mà luật cũ dùng để huỷ chiêu.
			g.pushAway(pusher, p, g.BodyR(p)*4)
			g.Events = nil

			const dt = 1.0 / 30
			seen := map[string]bool{}
			for i := 0; i < int((g.skillNum(c.channel)+0.4)/dt); i++ {
				g.Tick(dt)
				for _, e := range g.Events {
					if e.Kind == "SkillEffect" {
						seen[e.S] = true
					}
				}
				g.Events = nil
			}

			if seen[c.huy] {
				t.Errorf("%s: bị đẩy mà MẤT CHIÊU (thấy %q) — Q58 chốt: không cái nào mất chiêu hết", c.char, c.huy)
			}
			if !seen[c.done] {
				t.Errorf("%s: bị đẩy xong chiêu KHÔNG phát (không thấy %q)", c.char, c.done)
			}
			if p.channel.kind != "" {
				t.Errorf("%s: hết nhịp chờ mà chiêu vẫn treo", c.char)
			}
			// Một lần bấm trừ đúng một lượt — không hoàn, cũng không trừ thêm.
			if p.SkillCharges != before-1 {
				t.Errorf("%s: lượt %d, muốn %d", c.char, p.SkillCharges, before-1)
			}
		})
	}
}

// Hai đường DỪNG còn lại, cả hai đều đúng chữ spec — khoá để chúng không bị gỡ theo.
//
//   • CHẾT: §6.3 "bị chém chết trong lúc lấy hơi/húp thì mất chiêu".
//   • ĐANG QUA CỔNG: nhân vật không còn ở khu này, chiêu nổ ở đây là nổ vào chỗ trống.
func TestChannelStillDiesOnDeathAndTransit(t *testing.T) {
	for _, stop := range []string{"chết", "qua cổng"} {
		t.Run(stop, func(t *testing.T) {
			g := skillGame(t)
			p := put(g, "ba_tam_loa", Vec{X: 3000, Y: 3000}, 10, 20)
			giveCharge(p)
			if !g.CastSkill(p) {
				t.Fatal("không dùng được Loa Phường")
			}
			if stop == "chết" {
				g.DebugKill(p)
			} else {
				p.Transit = &Transit{Dest: Vec{X: 5000, Y: 5000}, DestZone: 1,
					OutAt: g.Time + 1, DoneAt: g.Time + 2}
			}
			g.Events = nil
			const dt = 1.0 / 30
			seen := map[string]bool{}
			for i := 0; i < int((g.skillNum("loa_channel")+0.4)/dt); i++ {
				g.Tick(dt)
				for _, e := range g.Events {
					if e.Kind == "SkillEffect" {
						seen[e.S] = true
					}
				}
				g.Events = nil
			}
			if seen["loa_het"] {
				t.Errorf("%s giữa lúc lấy hơi mà chiêu vẫn hét", stop)
			}
			if p.channel.kind != "" {
				t.Errorf("%s mà chiêu vẫn treo trong `p.channel`", stop)
			}
		})
	}
}
