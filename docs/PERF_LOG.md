# PERF_LOG — Sổ số liệu hiệu năng qua từng lượt tối ưu

> Đặt tại `docs/PERF_LOG.md`. **Agent cập nhật sau MỖI lượt tối ưu** (và sau mọi thay đổi có thể ảnh hưởng hiệu năng: VFX, bản đồ, kỹ năng...). Dữ liệu thô dạng máy đọc được ghi song song vào `docs/perf_log.csv`.
> Quy tắc vàng: **chỉ so sánh các lần đo cùng kịch bản** (cột `Kịch bản`). Số từ kịch bản khác nhau không được đặt cạnh nhau để kết luận.

---

## 1. Kịch bản đo chuẩn (không được đổi; muốn đổi thì tạo kịch bản mới)

| Mã | Lệnh | Mô tả |
|---|---|---|
| **S1** | `go run ./cmd/loadtest --scenario S1 --seed 7` | 40 nhân vật, 10 Đạo Tổ đủ kiếm đứng chụm 1 khu, 120s. Đo server + mạng. |
| **S2** | `node tools/browsertest --scenario S2 --net normal` | 10 tab Chrome headless, rải 5 khu, 5 tab lên Đạo Tổ, 60s chụm + 60s tản. Đo mạng + ổn định hình. |
| **S3** | `node tools/browsertest --scenario S2 --net slow4g` | Như S2 nhưng giả lập 4G yếu (100 ms, 1.6 Mbps / 750 Kbps). |
| **S4** | Chơi tay 1 tab có giao diện, `?debug=true`, máy chuẩn (ghi cấu hình ở §4) | Đứng giữa trận đông nhất 60s, đọc F3. Đo FPS thật. |
| **S5** | `go run ./cmd/sim --bots 40 --minutes 5 --seed 7` | Nhịp chơi (không phải hiệu năng): lượt chết, thời gian lên cảnh giới. |
| **S6** | `go run ./cmd/perfreport --real --since 7d` | Số liệu **người chơi thật** trên server LAN `:9999` (TELEMETRY_SPEC). Ghi cả số phiên N; N < 5 thì tự đánh dấu "ít mẫu, tham khảo". |
| **S9** | `node tools/browsertest/iphone.mjs <url> <giây>` | **WebKit giả lập iPhone** (DPR 3, 390×844): vào trận, đứng chỗ đông, đọc bộ nhớ texture. Dùng WebKit chứ không Chromium vì người báo lỗi dùng Safari iPhone. **Chỉ con số bộ nhớ là chuyển sang máy thật**; FPS ở đây là tốc độ vẽ phần mềm của máy dựng, không phải của iPhone. |
| **S10** | `node tools/browsertest/pingsource.mjs <url> <giây> [--cpu=N] [--daoto] [--tabs=N]` | **Trễ đến từ đâu**: chạy đồng thời ping luồng chính và ping trong Web Worker, cùng đường truyền cùng server. Chênh lệch = phần trễ do luồng chính bận. `--cpu=N` bóp CPU giả lập máy yếu; `--daoto` lên Đạo Tổ 1050 kiếm. |
| **S11** | `node tools/browsertest/cputrace.mjs <url> <giây> [--cpu=N] [--daoto]` | **Hồ sơ CPU luồng chính** (CDP `Profiler`, 1000 mẫu/giây): thời gian TỰ THÂN từng hàm. Trả lời "mỗi khung tốn N ms thì N ms đó nằm ở hàm nào". |
| **WANDER** | `node tools/browsertest/respawn-wander.mjs [client-dir] 120 4` | **Respawn 2 giây như người chơi gặp**: server riêng 9993, 60 bot, 4 tab đi lang thang 120 s, đọc thẳng `world.respawnBy` (tách do Despawn / do hết hạn / quái). `client-dir` trỏ vào `server/data/deploy-archive/<build>/client` để so theo build. Dao động giữa các lượt ~±10 — so khác biệt cỡ chục lần, không so 2 với 4. |
| **TEXLEAK** | `MINUTES=14 node tools/browsertest/texleak.mjs <url>` | **Rò rỉ texture theo thời gian**: vào trận rồi đi lang thang nhiều phút, mỗi 30 s đọc số texture đang giữ + MB. Mở trang với `?textrace=1` nên bảng cuối gom texture **theo nơi cấp phát** (tên tệp art, hay dòng mã dựng canvas). Kết luận đọc ở ĐỘ DỐC, không ở con số lẻ: MB nhấp nhô theo atlas đang nạp, còn rò rỉ thì SỐ TEXTURE đi lên một chiều. Phải chạy ≥ 10 phút — mọi kịch bản khác chỉ 20–120 s nên không kịch bản nào thấy được nó. |
| **QCOST** | `node tools/browsertest/qualitycost.mjs 20 --zone=2 --cpu=4 --runs=2` | **Mức chất lượng tốn ở đâu**: server riêng 9995, vào đúng một khu, CPU 4×, ép mức tay, hạ từng hiệu ứng bằng `?qf=`. FPS p1 với 2 lượt KHÔNG đủ mẫu; tin cột "cập nhật cảnh (ms)". |
| **S8** *(ngừng 01/11 — luồng bản đồ 5 Hz đã bỏ theo ADMIN_SPEC §5, `livemap.mjs` đã xoá; Q40)* | `node tools/browsertest/livemap.mjs <cổng>` | **Giá của trang quản trị** (ADMIN_SPEC §11): đo tick TB cao nhất khi KHÔNG ai xem bản đồ, rồi khi 2 admin xem ở 5 lần/giây, lấy hiệu. Trần 0,3 ms. |
| **S12** | `go run ./cmd/loadtest --scenario S12 --seed 7` | **Phòng 50 người** (spec v6.22 §9.1): 50 người thật + 20 bot (bật bot tay), 10 Đạo Tổ đủ kiếm chụm, 120s. In p95 TỪNG KHU (cửa sổ 10 s tệ nhất); ngưỡng mở giới hạn 50 là mọi khu < 4 ms **trên server thật**. |
| **S13** | `go run ./cmd/loadtest --scenario S13 --seed N` | **Sàn bot theo khu v6.35** (§9.5): 50 người thật + bot đủ sàn production (Thiên Đình 30, khu rìa 20 → ≈ 110 nhân vật), **5 bản đồ thật**, bot không tự tắt, 10 Đạo Tổ đủ kiếm, 120s. Điều kiện bật trên production: p95 TỪNG KHU < 4 ms. |
| **S7** | `cd client && npm run assets:size` + `node tools/browsertest/loadtime.mjs <url>` | **Dung lượng tải & thời gian vào trận** (GAME_SPEC §13.7). Hai nửa: dung lượng lấy từ manifest (chính xác tuyệt đối), thời gian đo trong Chrome có bóp mạng 4 Mbps / 10 Mbps / lần 2 có cache. |

Mỗi kịch bản chạy **3 lần**, ghi trung vị. Cùng máy, cùng commit build, đóng ứng dụng nặng khác.

**S6 là ngoại lệ và là kịch bản đáng tin nhất về trải nghiệm thật.** Nó không "chạy" lần nào
cả — số liệu do chính người chơi gửi về trong lúc chơi, trên máy thật và mạng thật. Dòng S6
được sinh **tự động 2 lần/ngày (12:00 và 23:30)** vào `docs/perf/real/`, luôn kèm build id.

Vì sao nó đáng tin hơn S1–S5: cả năm kịch bản kia chạy trên máy dev, và máy dev có GPU rời.
Ngày 30/10 đội test mất hẳn hình trên laptop GPU tích hợp vì một texture 1 GB mà **không một
kịch bản nào trong S1–S5 phát hiện được** — máy dev nuốt được 1 GB nên mọi con số đều đẹp.
S6 nhìn thấy đúng những máy đó.

Đầu mỗi phiên làm việc: chép các dòng S6 mới trong `docs/perf/real/` vào bảng §3.

## 2. Bộ chỉ số (cột cố định)

| Nhóm | Chỉ số | Đơn vị | Ngân sách | Nguồn |
|---|---|---|---|---|
| Server | Tick TB / p95 (khu nặng nhất) | ms | < 3 / < 5 | loadtest, F3 |
| Server | CPU process | % 1 lõi | – | loadtest |
| Mạng | Băng thông xuống TB / đỉnh mỗi client | KB/s | < 25 / < 40 | browsertest, F3 |
| Mạng | Gói lớn nhất | KB | < 6 | browsertest, F3 |
| Mạng | Ping p95 (S3) | ms | tăng < 20 so với phòng trống | browsertest |
| Client | FPS TB / 1% thấp nhất | fps | ≥ 60 / ≥ 45 | F3 (S4) |
| Client | Thời gian vẽ / frame | ms | < 4 | F3 |
| Client | Draw call / Sprite | số | < 200 / – | F3 |
| Client | Bộ nhớ texture | MB | < 300 | F3 |
| Hình ảnh | Khung có placeholder | số | **0** | F3 |
| Hình ảnh | Entity respawn trong 2s | số / phút | **0** | F3 |
| Hình ảnh | Đổi khu (cache / chưa cache) | ms | < 300 / < 1 500 | browsertest |
| Nhịp chơi | Lượt chết / bot / 5 phút | số | (theo dõi) | sim (S5) |
| Tải về | Gói chặn vào trận | MB | **< 8** | `assets:size` (S7) |
| Tải về | Toàn bộ game | MB | **< 80** | `assets:size` (S7) |
| Tải về | Vào trận lần đầu, 4G ~10 Mbps | s | **< 10** | `loadtime.mjs` (S7) |
| Tải về | Vào trận lần 2 (có cache) | s | (gần như 0 byte) | `loadtime.mjs` (S7) |

## 3. Bảng tổng hợp theo lượt

Mỗi lượt 1 dòng **cho mỗi kịch bản đã chạy**. Ô đạt ngân sách ghi ✅, vượt ghi ❌, không đo ghi `–`. Cột `Δ` so với **lượt trước cùng kịch bản**.

| # | Ngày | Commit | Lượt / thay đổi | Kịch bản | Tick TB / p95 (ms) | KB/s TB / đỉnh | Gói max (KB) | FPS TB / 1% | Vẽ (ms) | Draw call | Placeholder | Respawn/phút | Δ chính | Nút thắt còn lại |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 0 | 2026-10-2x | ? | **Mốc trước tối ưu** | S1 | 11.45 / 19.89 ❌ | 43.1 / – ❌ | 38.3 ❌ | – | – | – | – | – | – | ItemsAdded dồn 1 gói khi camera Đạo Tổ lùi xa; server tick vượt 3–5× |
| 0b | 2026-10-2x | ? | Mốc trước tối ưu (game thật 9 người, 1 912 entity) | S4\* | 3.40 / – | 61.7 / – ❌ | 3.0 | 60 / – ✅ | 1.0 ✅ | 245 ❌ | ? | ? | – | Băng thông; draw call |
| 1 | 2026-10-2x | ? | v4.9 bản đồ sinh động — bản đầu | S4\* | – | – | – | 36 / – ❌ | – | 611 ❌ | – | – | FPS 58 → 36 | Decal/hạt là Graphics riêng; duyệt 2 000 decal/frame; bóng vật cản Graphics |
| 2 | 2026-10-2x | ? | v4.9 — bake decal, gom chunk 2048, bake bóng | S4\* | – | – | – | ~58 / – | 0.9 ✅ | 118 ✅ | – | – | Draw call 611 → 118 | – |
| 3 | 2026-10-2x | ? | Sửa lỗi `geom.SegSegDist2` (sai dấu) | S5 | – | – | – | – | – | – | – | – | Lượt chết 304 → 84 / 5 phút (luật đúng) | Số đo nhịp cũ không còn giá trị |
| **4** | 2026-10-30 | `f5720c0` | **Mốc chuẩn** — sau tối ưu mạng (mục 27) + server (mục 26) | S1 | 1.56 ✅ / 3.33 ✅ | 8.6 / – ✅ | 6.8 ❌ | – | – | – | – | – | Tick 11.45 → 1.56 · gói 38.3 → 6.8 KB | Gói còn 6.8 KB vs ngân sách mới 6 KB; cần Protocol v2 nhị phân |
| 4 | 2026-10-30 | `f5720c0` | Mốc chuẩn (client, mạng thường) | S2 | 0.7 / 1.6 ✅ | 19.5 / 45.5 ❌ | 2.5 ✅ | 7.6 / 3.6 ⚠ | 2.5 ✅ | 0 ⚠ | chưa đo | chưa đo | — | Băng thông đỉnh 45.5 KB/s ở tab Đạo Tổ |
| 4 | 2026-10-30 | `f5720c0` | Mốc chuẩn (client, 4G yếu) | S3 | 0.3 / 0.5 ✅ | 7.7 / 13.6 ✅ | 0.6 ✅ | – | – | – | chưa đo | chưa đo | — | **Cột Đạo Tổ rỗng** — xem ghi chú dưới |
| 4 | 2026-10-30 | `f5720c0` | Mốc chuẩn (nhịp chơi) | S5 | – | – | – | – | – | – | – | – | Lượt chết 2.10 → **4.70** / bot / 5 phút | Do luật v5.8 (bị chém về sàn cảnh giới) |
| 6 | 2026-10-30 | `ab0f706` | **Sửa texture 1 GB** — `filterArea` bám khung nhìn + atlas 128 + boulder 512 | S4\*\* | – | – | – | 58 / – | 0.5 | 112 | 0 | – | Texture GPU **1 076 → 102 MB**; art tĩnh 607 → 378 MB | Vẫn còn placeholder/respawn (xem dòng 7) |
| 7 | 2026-10-30 | `d34def5` | Mở telemetry trên `:9999` — **lượt chạy kiểm chứng, KHÔNG phải người thật** | S6\*\*\* | 0.35 / 1.54 ✅ | 7.9 / 8.2 ✅ | 0.5 ✅ | 59 / 28 ⚠ | – | 54 ✅ | 12 ❌ | 13.50 ❌ | — | Placeholder và respawn vẫn vượt ngân sách → hướng A bước 2b |
| 8 | 2026-10-30 | `9bca2c9` | **NETCODE bước 2b** — DescRequest, nhân vật dự phòng, mờ ra 150 ms, View Pool | FLICKER | – | – | – | 60 / – | – | 36 | **0** ✅ | **0.4** ⚠ | Placeholder 252→**0** qua 16 lượt | Respawn chưa về 0 hẳn (2/16 lượt có 1) — cần `Despawn` tường minh ở bước 3 |
| – | 2026-10-30 | `20261030_2123_200e5bf` | **Người thật** 30/10 11:30 → 23:30 (N=68 phiên, 57 người) | S6 | 0.70 / 5.30 ✅ | 16.4 / 26.7 ⚠ | 3.8 ✅ | 59 / 28 ⚠ | – | 73 ✅ | 50 ❌ | 4.10 ❌ | **dòng S6 TỰ ĐỘNG đầu tiên** | FPS 1% thấp 28 (ngân sách 45); placeholder 50 và respawn 4.10 — đo trên build TRƯỚC bước 2b+§13.7 |
| 9a | 2026-10-30 | `200e5bf` | **Mốc TRƯỚC §13.7** — bộ nạp tải cả manifest trước trang chủ | S7 | – | – | – | – | – | – | – | – | – | Gói chặn **77.4 MB** (vượt 9.7×); tổng 201.5 MB (vượt 2.5×) |
| **9b** | 2026-10-30 | `b55c14f` | **§13.7 A — asset-pipeline + nhóm tải + màn hình tải** | S7 | – | – | – | 58 / – | 0.6 | 36 | **0** ✅ | – | Gói chặn 77.4 → **7.02 MB** ✅ · tổng 201.5 → **11.41 MB** ✅ · vào trận 10 Mbps **8.3 s** ✅ · lần 2 **2.8 s** | Dư ngân sách gói chặn chỉ 0.98 MB; `zone_thien_dinh` 3.24 MB là phần nặng nhất |
| **10** | 2026-10-31 | (phiên này) | **Trang chủ hiện ngay + tải gói lúc gõ tên** (chủ dự án chốt 31/10) | S7 | – | – | – | 60 / – | 0.32 | 40 | **0** ✅ | – | **Chờ thực** (bấm Vào chơi → trong trận) 10 Mbps 6.0 → **2.2 s**, Fast 4G 12.4 → **6.0 s**, có cache → **0.3 s** · trang chủ hiện 4.0 → **2.4 s** | Fast 4G dao động 2.4–9.4 s: 6 giây gõ tên chỉ phủ được ~40% gói 7 MB ở 4 Mbps |
| 13 | 2026-10-31 | (phiên này) | **v6.6 Tiên khí ×10** (từ ×20) — trần [1 000…15 000], `tien_frac_per_sec` 0.008 | S5 | – | – | – | – | – | – | – | – | Lên Đạo Tổ ôm 2 đài **62 → 31 phút** (mục tiêu spec ≈ 30) | Thiêu Đốt vẫn đúng 8/16/24/32/40 mỗi giây |
| **12** | 2026-10-31 | (phiên này) | **Protocol v2 bước nhỏ 1** — Entity Store: client hành động theo `Despawn`, giữ mô tả qua ranh giới | NETBENCH | – | – | 6.9 (v1) | – | – | – | **0** ✅ | **0** ✅ | respawn **0/4 lượt** với **4 lần quay lại THẬT** · placeholder 0/4 744 khung | Gói vẫn 6.9 KB — cần đường nhị phân v2, chưa làm |
| **11** | 2026-10-31 | (phiên này) | **Bộ nhớ GPU 1 426 → 150 MB** — chia ô nền 1 024 + huỷ ô xa (iPhone) | S4\*\* | – | – | – | 44 / – | – | 266 | 0 ✅ | – | Texture **1 426 → 150 MB đỉnh** (−89%) trên giả lập iPhone 2 phút chỗ đông | Chạy bằng Chromium giả lập, **chưa phải WebKit** (thiếu `libavif16`) |
| 11b | 2026-10-31 | (phiên này) | Như trên, máy bàn 1280×720 | S4\*\* | – | – | – | 58 / – | 0.81 | 118 | 0 ✅ | – | Texture **1 416 → 98 MB** (−93%) | – |
| 10b | 2026-10-31 | `494d517` | Q27 — nền đúng biome + trang trí bản đồ **vẽ ra thật** (543 vật trước đây vô hình) | S4\*\* | – | – | – | 60 / – | 0.32 | 40 | 0 ✅ | – | Băng Nguyệt Hồ (+91 vật): draw call 36 → 40, vẽ 0.6 → 0.32 ms | – |
| 10c | 2026-10-31 | `494d517` | Như trên, đo trên `:9999` SAU KHI DEPLOY — **khu nhiều trang trí nhất** | S4\*\* | – | – | – | 58 / – | 0.9 | 34 | 0 ✅ | – | Phàm Trấn, 139 vật trang trí, nền `concrete` mới: 58 fps · 34 draw call · hiệu chỉnh 0/giây | – |
| **18** | 2026-10-31 | `fc429eb`→ | **A4 trang quản trị xem bản đồ trực tiếp (ADMIN_SPEC §5)** | S8 | 1.412 → 1.417 ✅ | – | 50.8 (gói xem, không phải gói người chơi) | – | – | – | – | – | Tick +0.005 ms khi 2 admin xem 5 lần/giây (trần §11: 0.3) · gói xem 398 → 50.8 KB | – |
| **19** | 2026-10-31 | `1040dd6`→ | **Bước 5 iPhone: lỗi từ xa lên trang quản trị + sửa bộ đếm FPS** | S9 | – | – | – | 9.3 (tham khảo, WebKit phần mềm) | – | – | – | – | texMB đỉnh **113,5** / trần iOS 256 · FPS từ 0 → đo được thật | iPhone THẬT đạt **216 MB (84% trần)** với 7 nhân vật — xem B13 |
| **20** | 2026-10-31 | `e8717f1` | **Protocol v2 — snapshot nhị phân, bỏ hẳn msgpack đường nóng** | S1 | 1.17 ✅ / 2.19 ✅ | 3.9 / – ✅ | **4.4** ✅ | – | – | – | – | 0 | gói 5.5 → **4.4 KB** · băng thông 9.3 → **3.9 KB/s** · tick 1.47 → 1.17 ms | `ir` (vật phẩm rời tầm) nay chiếm 62% gói lớn nhất — 558 id × 5 byte trong một đợt |
| **20** | 2026-10-31 | `6cc900a` | Q30 — nhả atlas nhân vật không ai dùng | S9 | – | – | – | 15.5 (tham khảo) | – | – | – | – | texMB đỉnh 113.5 → **95.8** (máy rảnh) · texture 218 → 149 | **Số này DAO ĐỘNG theo số nhân vật khác nhau trên màn hình.** Đo lại lúc máy đang chạy bài 10 tab: 140 MB / 230 texture. Xem B13c. |
| **20** | 2026-10-31 | `c5a8ab5` | **Protocol v2 — bài 10 tab Chrome, mạng thường** | S2 | 1.3 ✅ / 3.0 ✅ | 6.8 / **23.4** ✅ | **2.0** ✅ | 11.7 / 1.4 | 0.6 ✅ | 341 | 0 | – | Băng thông đỉnh tab Đạo Tổ **45.5 → 23.4 KB/s** (ngân sách 40) · snapshot đỉnh 2.0 KB | FPS 11.7 là 10 tab Chrome trên MỘT máy, không phải máy người chơi |
| **20** | 2026-10-31 | `c5a8ab5` | **Protocol v2 — bài 10 tab, 4G yếu** | S3 | 1.4 ✅ / 3.1 ✅ | 7.1 / 11.9 (p95) ✅ | **3.8** ✅ | 20.6 / 6.8 | 0.6 ✅ | 222 | 0 | – | snapshot tệ nhất 3.8 KB (<6) · ping p95 264 ms · tick không đổi so với mạng thường | **Mẫu tệ nhất 73,6 KB/s** — xem ghi chú ở §4: bóp mạng làm gói dồn lại rồi về một đợt, nên con số tức thời vọt lên; p95 11,9 mới là mức thật |
| **21** | 2026-10-31 | `4d2d52e` | **Tách nguồn trễ ping (anh yêu cầu)** | S10 | – | – | – | 58.6 → 24.3 (p10, CPU 4×) | 0.7–3.6 | – | – | – | ping luồng chính p95 **27/12/10/79 ms** (1 tab rảnh / Đạo Tổ / 10 tab / CPU 4×) · ping Worker **0–1 ms** ở CẢ BỐN | **Trễ là do LUỒNG CHÍNH client**, không phải mạng hay server |
| **21** | 2026-10-31 | `4d2d52e` | Hồ sơ CPU: 41 ms mỗi khung nằm ở đâu | S11 | – | – | – | 24.3 (p10, CPU 4×) | 3.6 | 341 | – | – | giải mã gói **0,00 ms** · Pixi vẽ 3,6 ms · còn lại 37,7 ms | **Toàn bộ nằm trong PixiJS**: duyệt cây cảnh + gom batch, không có nút thắt nào trong mã game |
| **22** | 2026-11-01 | `b402f80` | **Respawn 2 giây: AOI có trễ áp cả trạng thái gửi đi (người + quái)** | WANDER | – | – | – | – | – | – | – | **31 → 2** / 8 phút-tab ✅ | Respawn 3,88 → **0,25**/phút-tab; quái 28 → **0**; do hết hạn 26 → **0** | 2 lần còn lại do `Despawn` đúng luật (ra quá lề 900 rồi quay lại) |
| 22 | 2026-11-01 | `b402f80` | Như trên — giá băng thông (cùng máy, trước/sau) | S1 | 1.35 → 1.41 ✅ / 2.30 → 2.37 ✅ | 3.4 → **4.1** / – | 3.6 → **4.0** ✅ | – | – | – | – | – | +0,7 KB/s vì gửi tiếp người/quái ngay ngoài mép | Trong ngân sách; chấp nhận để đổi lấy respawn ≈ 0 |
| **23** | 2026-11-01 | `477e84f` | **Mức chất lượng tốn ở đâu — tắt từng thứ** (khu 2, CPU 4×, RTX 3060) | QCOST | – | – | – | 59.9 / 30.0 (Vừa) · 59.9 / 29.9 (Cao) | 1.65 (Vừa) · 2.20 (Cao) | 112 · 141 | – | – | Cao = Vừa **+0,55 ms (+33 %)**, KHÔNG gấp đôi; `ambient` chiếm ~0,45 ms | Chưa đo được máy yếu thật — xem §6 B17 |
| **24** | 2026-11-01 | `a25fe91` | **Phòng 50 người: S12 trên staging (ARM Neoverse-N1, 4 nhân)** | S12 | 3.00 / **5.18** ❌ | 4.9 / – | 2.4 ✅ | – | – | – | – | – | Khu nặng nhất (Thiên Đình, 10 Đạo Tổ chụm) p95 **5.19 / 4.28 / 5.16 ms** (seed 7/8/9) ❌; 4 khu kia 1.6–2.3 ms | **Chưa mở 50** — giữ `max_humans` 20, Q35 |
| 24 | 2026-11-01 | `a25fe91` | Như trên — máy dev (i5-12400F) | S12 | 1.42 / 2.01 ✅ | 4.8 / – | 2.5 ✅ | – | – | – | – | – | Thiên Đình p95 2.02 ms, khu khác ≤ 0.60 ms | Máy dev đạt, server thật không — chỉ số server thật mới tính |
| 24 | 2026-11-01 | `a25fe91` | Đối chứng S1 trên staging (cùng máy, cùng lúc) | S1 | 2.26 / 4.20 | 5.3 / – | 2.6 ✅ | – | – | – | – | – | Thiên Đình p95 3.90 ms — 40 nhân vật đã sát ngưỡng | Staging chạy cả game thật (load 1.6) nên số này là trên máy có tải |
| 25 | 2026-11-01 | `5447e31` | Mục 1.3 đo lại — giả lập iPhone WebKit (máy rảnh) | S9 | – | – | – | 43.6 (tham khảo, WebKit phần mềm) | – | – | – | – | texMB đỉnh **110.3** / trần iOS 256 · lỗi JS 0 | So #20 (95.8, máy rảnh) +14.5 MB — trong biên dao động B13c |
| 25 | 2026-11-01 | `f8bbb8e` | Mục 1.3 — giá từng mức chất lượng (khu 2, CPU 4×, RTX 3060) | QCOST | – | – | – | Vừa / Cao / Thấp 59.9 / 29.9 · ĐT Thấp 59.9 / 59.5 | – | – | – | – | Như #23: mọi mức 60 FPS p50; "Cao −motes" p1 20.0 (1 mẫu) | Bước cuối của bài lỗi chờ trang chủ (timeout 60 s) — số các mức trên vẫn đủ |
| 25 | 2026-11-01 | `f8bbb8e` | Mục 1.3 — respawn khi entity ra/vào khung (60 bot, 4 tab × 120 s) | WANDER | – | – | – | – | – | – | – | **0.13** ✅ | respawn 1 (do Despawn đúng luật 1, do hết hạn 2 s 0) · lỗi JS 0 | So #22 (2 lần/4 tab): giữ ≈ 0 |
| 26 | 2026-11-01 | `0009e21` | Lượt cuối — sau B6–E17 (máy đang chạy 2 agent build/test song song) | S1 | 1.75 / **4.01** ❌ | 5.7 / – ✅ | 2.4 ✅ | – | – | – | – | – | So #22 cùng máy (1.35 / 2.37): p95 +1.64 ms — nghi do máy bận, chưa kết luận | B22 | **Máy quay giật: trần 60 FPS của Pixi bỏ khung** | 2–3 % khung đứng im trên màn 60 Hz; nhịp lệch trên 120/144 Hz | #30: wallhug `mayQuay` dung 2–3 % → 0 % | **Đóng** — `framepace.ts` | #30 |
| B20 |
| 26 | 2026-11-01 | `0009e21` | Lượt cuối — `assets:size` + `loadtime.mjs` (dev :9998) | S7 | – | – | – | – | – | – | – | – | gói chặn home 0.89 + boot 2.76 = **3.65 MB** ✅ · 4G 10 Mbps mở trang→trận 8.8 s ✅, bấm→trận 0.6 s · Fast 4G 13.0 s | B9 (4 Mbps) |
| 27 | 2026-11-01 | `87d7cd6` | Lượt cuối — đo lại S1 lúc máy rảnh (load 3,4) | S1 | 0.92 / **1.38** ✅ | 5.7 / – ✅ | 2.4 ✅ | – | – | – | – | – | Khu nặng nhất (Thiên Đình) p95 1.27 ms; 4 khu kia ≤ 0.39 ms. So #26 (4.01): chênh do máy bận, KHÔNG phải thoái lui | B20 đóng |
| 27 | 2026-11-01 | `87d7cd6` | Lượt cuối — WebKit giả lập iPhone, `:9999`, 45 s | S9 | – | – | – | 43.2 / – | – | 0 | 113.1 | – | lỗi 0 · 201 texture · 4990 sprite. So #25 (43.6 / 110.3): giữ nguyên | – |
| 28 | 2026-11-02 | `994e508`+ | v6.35 sàn bot theo khu — trước khi bật production (5 lần, máy đang bận, load ~8) | S13 | 1.99 / 3.55 ✅ (trung vị) | 4.9 / – ✅ | 2.8 ✅ | – | – | – | – | – | Khu tệ nhất mỗi lần: 3.51 · 3.75 · **4.74 ❌** (Linh Sơn, seed 3) · 3.70 (seed 3 chạy lại) · 3.60 — trung vị 3.70 | Thiên Đình p95 3.22–3.75 ms, biên ~7% so với 4 ms |
| 29 | 2026-11-02 | `bb1cd96` | v6.36 lớp hiển thị kỹ năng + event StatusStart/End (3 lần seed 7, load ~6) | S1 | – (chỉ ghi p95 khu) | – | – | – | – | – | – | – | Thiên Đình p95 **1.43 · 1.31 · 1.29 ms** (trung vị 1.31) ✅; 4 khu kia ≤ 0.92 ms. So #27 (1.27): giữ nguyên | – |
| 29 | 2026-11-02 | `bb1cd96` | v6.36 — WebKit giả lập iPhone, `:9999`, 45 s (load ~6–7) | S9 | – | – | – | 42.4 / – | – | 0 | **107.4** | – | lỗi 0 · 166 texture · 2146 sprite. So #27 (43.2 / 113.1 / 4990 sprite): không tăng | – |
| 30 | 2026-11-06 | (sau `362258a`) | Máy quay mượt: nhịp khung đều + nội suy nhân vật mình + máy quay đuổi 70 ms (`wallhug.mjs`, headless 60 Hz, 4 lần, dev :9998) | CAM | – | – | – | 60 / – | – | – | – | – | Độ giật máy quay đi thẳng **0,17–0,29 → 0,09–0,15**; khung màn hình đứng im **2–3 % → 0 %**. Nhánh màn tần số cao (vẽ mỗi 2 khung quét): khoảng cách khung p5/p50/p95 32,2 / 33,3 / 34,4 ms | B22 đóng |
| 33 | 2026-11-11 | `ec38aee` (trước sửa) | **Rò rỉ texture — đo trước**: 1 tab, đi lang thang, `?textrace=1` (dev :9998 / vite :5174) | TEXLEAK | – | – | – | 60 / – | – | – | – | – | 5 phút: **118 → 625 texture**, 82 → 202 MB — **91 texture/phút · +17,9 MB/phút**, một chiều. Nhóm phình: `mapview.noiseMask` 128×128 (387 tấm) | B23 mở |
| 35 | 2026-11-12 | `286d086` | **Bot chỉ quét mục tiêu TRONG TẦM + bỏ `math.Hypot` ở đường nóng** (đo bằng THỜI GIAN CPU, 2 lượt mỗi bên, cùng seed) | S13 | – | – | – | – | – | – | – | – | **CPU 25,8 → 19,4 giây** cho cùng 120 s trận đấu 110 nhân vật (**−24,7%**) · pprof: `nearestFarmTarget` 8,25% và `math.archHypot` 7,5% **biến mất khỏi top 12** | B26 (đường gửi gói nay là chỗ tốn nhất: `snapshotFor` 32% CPU) |
| 35 | 2026-11-12 | `286d086` | Như trên — tick đi đâu trong khu nặng nhất (Thiên Đình, 30 nhân vật, 10 500 kiếm) | S13 | 1.83 / 3.40 ✅ | – | – | – | – | – | – | – | va chạm **0,98 ms (54%)** · gửi gói 0,57 (31%) · bot AI 0,15 · **kỹ năng v6.48 0,00** | Kỹ năng KHÔNG phải thủ phạm |
| 34 | 2026-11-12 | `52adf2e` | **Tick NGƯỜI THẬT 13 ngày** (đọc `server_samples`, 4 963 dòng khu-có-người; `cmd/tickquery`) | S6 | 1.93 / **2.57** ✅ (trung vị p95) | – | – | – | – | – | – | – | Thiên Đình p95 4.80 vs khu khác 1.74–2.97 · 21–30 n.vật p95 5.27 · đông nhất từng gặp **3 người/khu** | B24, B25 mở — và xem §5 #34: cùng build, máy rảnh 2.13 → máy bận 6.03 |
| 33 | 2026-11-11 | (sau sửa) | **Rò rỉ texture — đo sau**: cùng bài, 14 phút | TEXLEAK | – | – | – | 60 / – | – | – | – | – | 14 phút: **191 → 224 texture** (nhấp nhô 168–276, KHÔNG có xu hướng), 141 → 133 MB (**−0,6 MB/phút**). Mặt nạ nền đứng ở 20 tấm | B23 đóng |
| 36 | 2026-11-12 | `9ba5e3a` (trước sửa) | **Rò rỉ bộ nhớ SERVER — đo trước** (`cmd/leakcheck`, 25 phút game, đồng hồ giả, 6 người vào/ra liên tục) | LEAK-SRV | – | – | – | – | – | – | – | – | heap **8,2 → 159,0 MB** sau 25 phút: **+6,5 MB/phút tuyến tính**, 31 500 object/phút. Ngoại suy 1 giờ = **420 MB** | B27 mở |
| 36 | 2026-11-12 | `c947f88` | **Rò rỉ bộ nhớ SERVER — đo sau** hai bản vá con trỏ (`itemGrid.remove`, `Manager.tryClose`) | LEAK-SRV | – | – | – | – | – | – | – | – | 60 phút / **2 703 lượt vào-ra**: heap mỗi phòng **+2,9 %** (+0,01 MB/phút); sau khi mọi người rời heap **8,30 → 0,92 MB**, goroutine ±0 | B27 đóng |
| 36 | 2026-11-12 | `c947f88` | **Rò rỉ bộ nhớ CLIENT** (`leakcheck.mjs` 30 phút, 50 lượt đổi khu, 9 lượt chết) | LEAK-CLI | – | – | – | 60 / – | – | – | – | – | So phút 5: texMB **−0,0 %** ✅ · display object −7,4 % ✅ · texture +24,5 % ❌ · JS heap +37,3 % ❌. Nhưng phút 20–25 ↔ 25–30: texture **+1,0 %**, heap **−0,5 %** → chạm TRẦN, không dốc | **Q53** — mốc phút 5 của §13.9 quá sớm cho game này |
| 37 | 2026-11-12 | `9ba5e3a` | **PixiJS 8.22.0 → 8.23.0 — CHƯA ĐO ĐƯỢC** | S1/S4 | – | – | – | – | – | – | – | – | Máy bận cả ngày: load/nhân **2,17 · 2,59 · 3,87** (12 nhân) — luật 16 cấm kết luận. Nâng cấp vẫn deploy vì nó là bản vá lỗi (#12259 mất texture sau khi đổi ngữ cảnh, #12369 rò bộ nhớ `CanvasTextPipe`) | **B29 mở** — nợ một lượt S1+S4 trước/sau lúc máy rảnh |
| 38 | 2026-11-12 | `ca3c42f` | **Tối ưu client bước 1 — vòng kiếm xuống GPU** (bể hạt khai TĨNH, bỏ 3 lượt `clear()` mỗi khung) | RINGCOST | – | – | – | – | – | – | – | – | Giá vẽ riêng vòng kiếm (bật/tắt trong cùng lượt, CPU 4×, ~1 050 kiếm, 11–13 người): **+6,87 → +0,19 ms**, FPS −3,1 → ±0,3 | B30 mở — Pixi vẫn vẽ 19,8 ms KHI ĐÃ TẮT HẾT vòng kiếm |
| 38 | 2026-11-12 | `ca3c42f` | Mốc đầy đủ của bước 1 (bảng `weakperf`, máy rảnh 0,33–0,47/nhân, 3 lượt) | S14 | – | – | – | 60 / 34 / 23 (CPU 1×/4×/6×, trung vị) | – | 325–393 | – | – | **Pixi vẽ 4,00 / 15,89 / 21,72 ms** · toàn bộ JS game 0,99 / 2,18 / 3,63 ms | Mục tiêu CPU 6× p50 ≥ 30 **CHƯA đạt** (23) |
| 39 | 2026-11-13 | `e756429` | **Cảnh thử cố định `?scene=testbed`** — bàn cân A/B cho mọi lượt tối ưu đồ hoạ | TESTBED | – | – | – | 60 / 60 / 60 (CPU 1×/4×/6×) | – | 23 | – | – | Độ tự lặp so ảnh: **0,002/255 · 32 trên 921 600 pixel**. Đối chứng âm (tắt sạch vòng kiếm): 36/255 · 66% | Thay `weakperf`/`ringcost` ở vai trò SO HAI BUILD |
| 39 | 2026-11-13 | `26b13cc` → `ca3c42f` | **Đo lại BƯỚC 1 trên cảnh thử** (cùng 23 lô vẽ, cùng 475 nút) | TESTBED | – | – | – | 60/60/54 → 60/60/**60** | – | 23 | – | – | Pixi vẽ **2,52 → 1,27** (1×) · **8,92 → 3,30** (4×) · **14,29 → 5,70 ms** (6×). Hình: lệch 0,001/255, 19 pixel — dưới nhiễu tự lặp | Số cũ "6,87 → 0,19 ms" (#38) **BỎ** — xem §5 #39 |
| 40 | 2026-11-13 | `e756429` | **B29 — PixiJS 8.22.0 vs 8.23.0** trên cảnh thử, 3 vòng XEN KẼ, máy rảnh 0,37–0,53/nhân | TESTBED | – | – | – | 60 / 60 / 60 ở CẢ HAI bản | – | 23–24 | – | – | Pixi vẽ ms (trung vị 3 vòng) — 8.23: **1,70 / 3,19 / 4,58**; 8.22: **1,62 / 2,87 / 3,95** (CPU 1×/4×/6×). Chênh 0,08–0,63 ms, NHỎ HƠN biên dao động trong cùng một bản (0,96–1,06 ms) | **B29 đóng** — giữ 8.23 |
| 41 | 2026-11-13 | `9136599` | **Mục 5 bước đo — lô vẽ theo TỪNG LỚP** (`drawbreak.mjs`), cảnh thật 3 người, Đạo Tổ 1 050 kiếm | S15 | – | – | – | – | – | **243** | – | – | `entities` **120 lô** (86 nguồn texture, 218 Graphics) · `ground` **100 lô** (48 MASK) · 12 lớp còn lại cộng lại 23 | Mục tiêu < 120 lô · B30 |
| 42 | 2026-11-13 | `9d55f89` | **§13.10 — SỔ VRAM theo hạng mục, hiện trạng TRƯỚC khi sửa** | VRAM | – | – | – | – | – | – | – | – | Cảnh đông 1080p@1, chất lượng Vừa: **281–301 MB / trần 50**. Cảnh thử cố định: **63,3 MB / 50**. Vượt ở 5 trên 6 hạng mục | §13.10 mục 1 xong |
| 43 | 2026-11-13 | `d9bfcf0`+ | **§13.10 mục 2 — nền bằng SHADER TRỘN** (bỏ bake RenderTexture, bỏ mask) | VRAM | – | – | – | – | – | 34 (ground) | – | – | Cảnh thử: `Nền` **43,1 → 6,5 MB**, tổng **63,3 → 25,5 MB (ĐẠT trần 50)**. Cảnh đông: tổng **280,9 → 225,3 MB**. Lô vẽ ground 4 → 34 | Hình: 1,13/255 · 0,60% pixel |
| 44 | 2026-11-13 | `938ec34`+ | **§13.10 mục 6 — bloom nửa độ phân giải + chỉ tồn tại khi có hiệu ứng** | VRAM | – | – | – | – | – | – | – | – | "Bộ đệm khung · bộ lọc" **79,5 → 30,4 MB** · tổng cảnh đông **213,6 → 185,2 MB**. Hình: 0,003/255 | Trần hạng mục 12 MB — còn nợ ColorMatrix nền |
| 45 | 2026-11-13 | `d89625a`+ | **§13.10 mục 1 — bỏ `ColorMatrixFilter` trên lớp nền** (đưa ma trận màu vào shader trộn) | VRAM | – | – | – | 60/60/60 (CPU 1×/4×/6×) | – | 54 (thử) · 424 (đông) | – | – | Bộ đệm khung **30,4 → 27,8 MB** · tổng cảnh đông **185,2 → 180,8 MB**. Hình: **0,075/255 · 22 pixel** | Lô vẽ ground 5 → 74 ở cảnh đông — xem §5 |
| 46 | 2026-11-13 | `8b43e64`+ | **Lớp nền gộp thành MỘT geometry + atlas mặt nạ 1024²** | VRAM | – | – | – | 60/60/60 | – | **3** (ground) · 162 (đông) | – | – | Tổng VRAM cảnh đông **180,8 → 140,6 MB** · `Nền` **cố định 8,00 MB** (3 texture). Cảnh thử: 54 → **26** lô vẽ, Pixi vẽ 1,42/2,88/4,14 ms | Hình: 0,100/255 |
| 47 | 2026-11-13 | `9f300ff`+ | **Bỏ HẲN `ColorMatrixFilter`** — decal/trang trí chỉnh màu lúc build trong asset-pipeline | VRAM | – | – | – | 60/60/60 | – | 24 (thử) | – | – | "Bộ đệm khung · bộ lọc" **→ 0,00 MB** (không còn filter nào). Cảnh thử tổng **25,45 → 23,59 MB**. Gói chặn vào trận 4,47 MB (ngân sách 8) | Hình: **0,030/255 · 63 pixel — ĐẠT** |
| 48 | 2026-11-13 | `9f42ddc`+ | **§13.10 mục 3 — KTX2** (UASTC nhân vật/vật phẩm/VFX · ETC1S nền/vật cản/decal/UI) | VRAM | – | – | – | 60/60/60 | – | 28 (thử) | – | – | Cảnh thử **23,59 → 15,53 MB**; atlas nhân vật **6,75 → 1,69 MB**. Tải về `home` 0,90 → 1,07 · `boot` 2,69 → 3,13 · toàn bộ 8,51 → 11,69 MB | Hình: 2,30/255 (nén khối) |
| 49 | 2026-11-13 | `e49be2f`+ | **§13.10 mục 4 — trần 6 atlas nhân vật** | VRAM | – | – | – | – | – | – | – | – | `Atlas nhân vật` cảnh đông **16,44 → 14,56 MB** (đạt trần 24). Tổng cảnh đông **71,0 MB** / trần 50 — CHƯA ĐẠT | Hình: 0,003/255 |
| 50 | 2026-11-13 | `d429f20`+ | **Cổng kiểm 4 điều + ba chỗ ngốn VRAM do MÃ GAME dựng** | VRAM | – | – | – | – | – | – | – | – | Cảnh đông **95,5 → 67,4 MB**: váy chân vật cản 256→128 (−12,5), bloom 1/4 độ phân giải (−12,2), nền minimap 512→256, decal vào ETC1S | Hình: 0,13/255 |
| 51 | 2026-11-13 | `703b807`+ | **Lọt trần 50 MB**: ảnh < 512 px luôn ETC1S · vật cản `maxPx` 384 · mặt nạ nền 64²/ô | VRAM | – | – | – | – | – | – | 0 | – | Cảnh đông **67,4 → 46,3 MB** ✅. 8 MB "chưa khai" hoá ra là canvas CHỮ của `CanvasPool` | Chữ 8,78 / trần 2 (B34) |
| 52 | 2026-11-13 | `2b1c592` | **KTX2 đang đánh đổi VRAM lấy LÔ VẼ** — nhân sẵn alpha lúc nén | VRAM | – | – | – | – | – | **704 → 150** (đông) · 184 → 61 (thử đông) | 0 | – | Chế độ alpha lệch nhau giữa canvas và KTX2 cắt lô vẽ ở MỖI sprite | Chữ; vật cản/decal |
| 53 | 2026-11-14 | `df58405` | **Chữ gộp một atlas font + atlas 1024 cho điện thoại** | VRAM | – | – | – | – | – | – | 0 | – | Chữ **8,78 → 1,70 MB** ✅ · máy tính **29,6–34,9 / 50** ✅ · **điện thoại 25,9–29,8 / 32** ✅ | Vật cản/decal 9,5 / trần 6 |
| 54 | 2026-11-14 | `de6315d` | **Rà bài đo + sửa §7.1** (chết lúc mất kết nối, vào lại ngay) | – | – | – | – | – | – | – | 0 | – | Thêm `daily.mjs` (15 bước, có đối chứng âm) vào cổng deploy; thêm sự kiện `long_frame` kèm breadcrumb | B36 khựng 8–87 s chưa rõ |

\* Dòng có dấu `*`: đo trước khi chuẩn hóa kịch bản, chỉ để tham khảo, **không dùng làm mốc so sánh**. Lượt tối ưu kế tiếp phải chạy lại đủ S1–S4 để tạo **mốc chuẩn mới (#4)**.

\*\* Dòng #6 đo bằng **một tab headless** (`--use-gl=angle --use-angle=gl`), không phải S4 đúng
nghĩa (S4 cần tab có giao diện, người ngồi đọc F3 60 giây). Con số FPS ở đây chỉ để chứng minh
hình **không hỏng** sau khi sửa; số FPS thật của máy người chơi phải lấy từ S4 hoặc S6.

\*\*\* Dòng #7 là **lượt chạy kiểm chứng đường ống telemetry**, không phải số liệu người thật:
N = 1 phiên và phiên đó là tab headless của chính tôi. Ghi lại để đối chiếu khi dòng S6 **thật
sự tự động** đầu tiên xuất hiện. Hai ô ❌ (12 khung placeholder, 13.50 respawn/phút) **là số
thật** và là phần dư của NETCODE bước 2a — chúng chính là việc của bước 2b.

## 4. Máy đo chuẩn

| Vai trò | Cấu hình |
|---|---|
| Server / loadtest | Intel Core i5-12400F (6 nhân / 12 luồng), 32 GB RAM, Linux Mint 22.3 (nhân 7.0.0) |
| Client S2–S3 (headless) | Cùng máy trên · Chromium 156.0.8078.4 (Playwright) · 10 tab 960×540 |
| Client S4 (có giao diện) | Cùng máy trên · AMD Radeon RX 570 (RADV) · Chromium 156 · 1 tab 1280×720 |
| Điện thoại (khi có) | _(chưa đo)_ |

**Hai điều phải nhớ khi đọc số S2/S3**, nếu không sẽ kết luận sai:

1. **Chrome headless vẽ WebGL bằng CPU (SwiftShader) nếu không ép dùng GPU.** Mười tab
   SwiftShader tranh nhau 12 luồng thì chính việc vẽ trở thành nút thắt, và FPS trong S2/S3
   **không nói gì về máy người chơi**. Các kịch bản ở đây chạy với
   `--use-gl=angle --use-angle=gl` để dùng card thật; đo được `--use-angle=vulkan` → RADV,
   `--use-gl=swiftshader` và `--use-gl=egl` đều rơi về CPU.
2. **Server phải chạy tách lõi khỏi trình duyệt.** Không tách thì tick 2,55 ms bị thổi lên
   **269 ms** chỉ vì goroutine bị hệ điều hành gạt ra liên tục — số đo thành vô nghĩa.
   S1 chạy một mình nên không dính; S2/S3 dùng `taskset`.

FPS thật của máy người chơi chỉ lấy từ **S4** (một tab, có giao diện, GPU thật).

## 5. Chi tiết từng lượt

### Lượt #28 — Máy yếu: vòng kiếm chỉ xoay, lớp trạng thái chỉ vẽ khi đổi (2026-11-11)

**Đo bằng BỘ ĐẾM CÔNG VIỆC, không chỉ bằng mili-giây.** Máy dev dùng chung với việc khác
nên con số thời gian nở ra co lại theo tải (luật 16). Hai bộ đếm mới (`ringWork`,
`statusWork`, đọc qua `window.__stats()`) đếm SỐ LẦN GHI và SỐ LẦN VẼ LẠI — không đổi theo
tải máy. Cả hai cột "trước" và "sau" đo trong CÙNG một khung hình: `ringWouldWrite` là số
lần đường cũ **sẽ** ghi ở đúng khung đó.

Cảnh đo: phòng dev, 9–12 người trong tầm nhìn, 311–368 thanh kiếm trên màn hình.

| Chỉ số (trung vị mỗi khung) | Trước | Sau |
|---|---:|---:|
| Lần đặt lại thanh kiếm (x, y, góc) | **933–999** | **0** (trung bình 8–31, đỉnh 409 lúc dựng lại) |
| Lớp trạng thái: vẽ lại / lượt gọi | 1,00 | **0,27** (≈ 15 nhịp/giây thay vì 60) |

Thời gian (weakperf, CPU 4×, 3 lượt mỗi bên, load 0,80–1,84 — ghi kèm vì nó ảnh hưởng):

| | Trước | Sau |
|---|---|---|
| Cột `players` | 2,95 · 3,99 · 4,96 ms | 0,94 · 1,60 · 3,01 ms |
| trong đó vòng kiếm | 0,40 · 1,21 · 1,35 | 0,12 · 0,44 · 1,31 |
| trong đó trạng thái | 0,57 · 1,18 · 1,42 | 0,16 · 0,24 · 0,66 |
| FPS | 11 · 13 · 13 | 23 · 26 · 27 |

FPS gấp đôi là con số DỄ NHẦM: lượt "trước" chạy lúc máy tải 1,13–1,84 còn lượt "sau"
0,80–1,12. Bằng chứng thật nằm ở hai bộ đếm công việc, không ở FPS.

**Netcode không bị kéo theo**: `gomdon-smooth` sau khi viết lại — ĐẠT, **0 nhảy cóc, 0
đứng hình** trên 1 165 khung vẽ (lượt máy rảnh; hai lượt còn lại máy bận nên không tính).

**Kiểm hình không đổi**: chụp cùng một cảnh trên bản cũ (server phục vụ
`deploy-archive/20261111_1248_ec20f26/client`) và bản mới — vòng kiếm cùng bố cục, cùng
vệt mờ, cùng màu từng vòng. Và vòng vẫn QUAY: so ĐIỂM ẢNH hai khung cách nhau 140 ms,
bản cũ 37,4% điểm đổi, bản mới 37,2%. (So byte PNG thì vô nghĩa — nén lại là cả luồng
byte đổi, lần đầu tôi đo đúng kiểu đó và ra "100% khác" ở cả hai bên.)


### Lượt #4 — Mốc chuẩn sau tối ưu mục 26+27 (2026-10-30, commit `f5720c0`)

Mục tiêu: tạo **mốc chuẩn** để mọi lượt NETCODE v6 so vào (CHANGES_v6 mục 7). Các dòng #0–#3
đo trước khi chuẩn hoá kịch bản nên không dùng để so nữa.

Thay đổi so với #0: tối ưu mạng (CHANGES_v4 mục 27) + server (mục 26) — xem commit `d132a60`.

Kết quả S1 (trung vị 3 lần, `go run ./cmd/perfreport`):

| Chỉ số | Trước (#0) | Sau (#4) | Δ | Ngân sách §2 |
|---|---|---|---|---|
| Tick TB | 11.45 ms | **1.56 ms** | −86% | < 3 ✅ |
| Tick p95 | 19.89 ms | **3.33 ms** | −83% | < 5 ✅ |
| Gói lớn nhất | 38.3 KB | **6.8 KB** | −82% | < 6 ❌ |
| Băng thông xuống | 43.1 KB/s | **8.6 KB/s** | −80% | < 25 ✅ |
| CPU process | – | 5% một lõi | – | – |

Nút thắt tìm được (có bằng chứng, xem commit `d132a60`):
1. `ItemPicked` — **173 sự kiện / 8.1 KB / 74% gói** (mổ gói bằng `cmd/loadtest`) — đã sửa.
2. `sparseRingsTouch` — **57% CPU** (pprof) — đã sửa bằng cách chỉ xét vòng ngoài cùng.
3. `expireItems` — **21% CPU** (pprof) — đã sửa bằng danh sách viên có hạn riêng.

**Chưa đo được, và vì sao** (không ghi bừa vào bảng):
- **S4 (FPS thật)**: cần một tab có giao diện, người ngồi xem 60 giây. Tôi không chạy được
  kịch bản này; các cột FPS phải do chủ dự án chạy tay rồi điền.
- **S3 cột Đạo Tổ rỗng**: dưới 4G yếu + 10 tab, cả 5 tab cần nâng lên Đạo Tổ đều mất ngữ
  cảnh WebGL (`PixiJS Error: Could not initialize shader`), `glrecover` tải lại trang, nên
  lúc nâng cấp thì `window.kx` chưa có → 0/5 tab lên được Đạo Tổ. **Số S3 hiện chỉ phản ánh
  tab thường.** Đây là lỗi của BÀI ĐO, không phải của game.
- **Draw call ở S2 ra 0.0**: bộ đếm draw call không hoạt động ở cấu hình headless đang dùng.
  Không được đọc "0 draw call" là tốt — nó là **số không đo được**.

Tác dụng phụ đã biết:
- **Nhịp chơi đổi**: lượt chết 2.10 → **4.70 / bot / 5 phút** (S5). Không phải hồi quy hiệu
  năng — là hệ quả của luật v5.8 (bị chém thì thanh về sàn cảnh giới, nên nhiều người rơi
  về Luyện Khí, nơi bị chém là chết). Ghi lại vì quy tắc §7.4 đòi ghi cả chỉ số xấu đi.

Việc tiếp theo đề xuất:
1. Sửa bài đo trước khi làm tiếp: S3 phải nâng được Đạo Tổ, và bộ đếm draw call phải chạy.
   Đo bằng một thước hỏng thì mọi kết luận sau đó đều không tin được.
2. NETCODE bước 2 (chống nhấp nháy) — xem `docs/NETCODE_PLAN.md`.
3. Gói 6.8 KB vs ngân sách mới 6 KB: cần Protocol v2 nhị phân (bước 3), msgpack còn tên
   trường nên vẫn tốn ~35% mỗi entity.

---

### Lượt #5 — NETCODE bước 2a: chống nhấp nháy & placeholder (2026-10-30, nhánh `netcode-2a`)

Mục tiêu: hai chỉ số §1 đang hỏng hẳn — entity respawn trong 2 s, và khung có placeholder.
Cả hai ngân sách đều là **0**.

Thay đổi (NETCODE_SPEC §4.3, §4.4, §5 Hiển thị 4–5):
- `state.ts`: giữ entity thêm **2 giây** sau khi vắng mặt, thay vì xoá ngay khi vắng một gói.
- `scene.ts` + `PlayerSprite.setCharacter`: đổi nhân vật **tại chỗ**, không huỷ rồi dựng lại.
- Mờ dần vào 120 ms khi nhân vật lọt vào khung hình.

Kết quả (`flicker.mjs`, **bot đi qua lại đúng mép khung nhìn 30 giây**, như bài kiểm tra §7):

| Chỉ số | Trước | Sau | Ngân sách §1 |
|---|---|---|---|
| Entity respawn trong 2 s | **38** | **0** | 0 ✅ |
| Khung có placeholder | **462 / 596 (78%)** | **0 / 595** | 0 ✅ |
| Entity rời đi (thật) | 44 | 3 | – |

44 → 3 là đúng: ba lần còn lại là entity rời đi **thật** và được xoá sau 2 giây chờ.

> ⚠ **Sửa lại ngày 30/10 — hai ô "0 ✅" ở trên chỉ đúng với SERVER TEST, không đúng với
> `:9999` thật.** Bảng trên đo trên một server test dựng riêng, ít người, bot do chính bài
> test thả ra. Chạy lại đúng `flicker.mjs` đó trên `:9999` (nhiều người, 5 khu, bot chuyển
> khu liên tục) ra **respawn 3 / 0 / 1 / 1 / 0 và placeholder 252 / 0 / 24 / 4 / 0 qua 5 lượt**
> — tức là **chưa đạt ngân sách**, và biến thiên lớn giữa các lượt.
>
> Telemetry trên `:9999` xác nhận lại bằng số liệu độc lập: **12 khung placeholder, 13.5
> respawn/phút** (dòng #7).
>
> Bài học, ghi ra để không lặp lại: tôi kết luận "đạt ngân sách" sau MỘT lượt đo trên một
> môi trường yên tĩnh hơn môi trường thật. Một lượt đo xanh trên server test không chứng minh
> được gì về server có người chơi.

Nút thắt **B3 mở lại** (xem §6): phần dễ đã xong, phần còn lại thuộc bước 2b.

Bị chặn / chưa làm được:
- **View Pool** (§5 L2) và **mờ dần RA 150 ms** chưa làm — thuộc bước 2b, cần chỗ giữ view
  sau khi despawn. Bản 2a đã đủ đưa hai chỉ số về 0, nên tách ra cho commit gọn.
- `DescRequest`, cấm placeholder ở build thật, `check:assets` — bước 2b.

Tác dụng phụ / rủi ro:
- Người **rời phòng thật** nay còn đứng im tối đa 2 giây trước khi biến mất. Đúng ý
  NETCODE §4.3 (`Despawn` sau 2 s ngoài tầm), nhưng là thay đổi nhìn thấy được.
- Bộ nhớ: tối đa thêm 2 giây entity trong bảng — không đáng kể ở quy mô 60 nhân vật.

Việc tiếp theo: bước 2b (View Pool, mờ ra, cấm placeholder build thật, `check:assets`).

---

### Lượt #6 — Texture 1 GB làm hỏng hình trên laptop (2026-10-30, commit `ab0f706`)

Khởi nguồn **không phải từ một kịch bản đo**, mà từ ảnh chụp của đội test: trên laptop + wifi,
mặt đất và nhân vật mất hẳn texture, chỉ còn nét viền trắng.

Đo trên máy thật (`renderer.texture.managedTextures`), không đoán:

| Chỉ số | Trước | Sau |
|---|---|---|
| Tổng texture GPU lúc đang chơi | **1 076 MB** | **102 MB** |
| Tấm lớn nhất | 16384×16384 = **1 024 MB** | 1969² = 14.8 MB |
| Art tĩnh (tổng mọi ảnh trong manifest) | 607 MB | 378 MB |
| FPS / draw call (1 tab headless) | 58 / 112 | 58 / 112 |

**Nguyên nhân chính** — `ground.filters` và `decor.filters` đặt bộ lọc màu lên container trải
khắp bản đồ 12 000×12 000. PixiJS dựng render texture bằng cỡ container, làm tròn lên lũy
thừa 2 là 16 384² ×4 byte = 1 GB cho **một** tấm. Laptop GPU tích hợp có `MAX_TEXTURE_SIZE`
8 192 hoặc thiếu VRAM nên cấp phát hỏng. Sửa bằng `filterArea` bám khung nhìn — bộ lọc chỉ
đổi màu từng điểm ảnh, không lấy mẫu điểm bên cạnh, nên cắt vùng cho kết quả y hệt.

**Art thừa cỡ** — đo cỡ vẽ thật rồi mới cắt:

| Thứ | Ảnh nguồn | Vẽ ra màn hình | Kết luận |
|---|---|---|---|
| Nhân vật | 256 px | 87 px (Luyện Khí) / 30 px (Đạo Tổ) | → 128 px, 220 → 55 MB |
| boulder | 1024 px | rộng TB 208 đơn vị bản đồ | → 512 px, 80 → 20 MB |
| items / buffs / decor | 256 px | 54–69 px | → 128 px |
| **cổng, tường, quầy hàng** | 512 px | 220–360 px | **giữ nguyên** — 512 là đúng cỡ |

Dòng cuối là chỗ đáng nhớ: nếu cắt theo cảm giác "cái gì cũng to quá" thì đã cắt nhầm cổng
và tường xuống 256 và làm rỗ hình ở mức thu phóng gần.

**Vì sao không kịch bản nào trong S1–S5 bắt được**: cả năm chạy trên máy có GPU rời, nuốt
được 1 GB. Đây chính là lý do S6 tồn tại.

### Lượt #7 — Mở telemetry trên `:9999` (2026-10-30, commit `d34def5`)

Không phải một lượt tối ưu — là lượt **bật dụng cụ đo**. Ghi vào sổ vì nó đổi cách mọi lượt
sau này được đo.

Chạy kiểm chứng đầu-cuối 45 giây trên `:9999`: 1 phiên, 4 mẫu, đủ 7 mục §4.1, nhận đúng
nhóm thiết bị, và mục 5 ghép được client ↔ server (tick p95 1.68 ms lúc client tụt khung).

Ngưỡng §4.3 tự báo ngay hai thứ: **12 khung placeholder** và **9 lần respawn trong 2 giây** —
cả hai là phần dư của NETCODE bước 2a mà bảng #5 trước đó ghi nhầm là "0 ✅".

Chi phí đo được: **không có mẫu nào vượt 1 KB/s**, và FPS trong lượt có telemetry không khác
lượt không có (58–59 cả hai) — đạt ràng buộc §1.1 và §1.2.

### Lượt #9 — Dung lượng tải: 77,4 → 7,0 MB (2026-10-30, GAME_SPEC §13.7 phần A)

Mục tiêu: người chơi phàn nàn "chờ tải rất lâu". Ngân sách §13.7 là **gói chặn vào trận
≤ 8 MB, toàn bộ ≤ 80 MB, vào trận lần đầu ở 4G ~10 Mbps ≤ 10 s**.

**Đo trước đã tìm ra nguyên nhân, và nó không phải "ảnh quá nặng".**
`AssetStore.preload()` tải **mọi tệp .png trong manifest** rồi mới hiện trang chủ — 547 tệp,
**77,4 MB**, trong đó có cả bộ art của 10 nhân vật và vật cản của cả 5 khu bản đồ, chỉ để
hiện một ô nhập tên. Nén ảnh thôi thì không đủ: 77,4 MB giảm 84% vẫn là 12 MB chặn người
chơi, vẫn vượt ngân sách.

Thay đổi:
1. `assets/src` (nguồn) / `assets/dist` (phát hành) — §13.7 mục 2.
2. `tools/asset-pipeline`: PNG → WebP (q72–82), thu nhỏ về kích thước hiển thị, tên tệp kèm
   hash nội dung, `manifest.json` v2 có byte + nhóm tải. Có bộ đệm (chạy lại: 0,2 s).
3. **Nhóm tải** `home / boot / zone_<khu> / char_<nhân vật> / fx_high / audio / debug`.
   Nhóm khu suy ra từ `maps/*.tmj` (loại vật cản thật của từng khu), không gõ tay.
4. Server: tệp có hash → `Cache-Control: immutable` 1 năm; `manifest.json` → `no-cache`;
   gzip cho JS/JSON/CSS/font.
5. Màn hình tải HTML/CSS nội tuyến trong `index.html`, thanh **theo byte**, nhân vật mình
   chọn chạy trên thanh, mẹo đổi mỗi 4 s, nút "Thử lại" tải tiếp.
6. `npm run assets:budget` chặn build khi vượt ngân sách; đã vào `npm run build` và CI.

Kết quả:

| Chỉ số | Trước (#9a) | Sau (#9b) | Δ | Ngân sách |
|---|---|---|---|---|
| Gói chặn vào trận | **77.4 MB** | **7.02 MB** | −91% | < 8 MB ✅ |
| Toàn bộ game | 201.5 MB | **11.41 MB** | −94% | < 80 MB ✅ |
| Số tệp chặn | 547 | 348 | −36% | – |
| Hiện trang chủ (4 Mbps) | (không hiện tới khi tải xong) | **4.0 s** | – | – |
| Vào trận, 4G ~10 Mbps | – | **8.3 s** | – | < 10 s ✅ |
| Vào trận, Fast 4G (4 Mbps) | – | 16.4 s | – | (ngoài ngân sách) |
| Vào trận lần 2 (cache) | – | **2.8 s**, 0.06 MB qua dây | – | gần như 0 ✅ |
| Khung có placeholder trong trận | – | **0** | – | 0 ✅ |
| FPS / vẽ / draw call | – | 58 / 0.6 ms / 36 | – | không xấu đi |

**Ba thứ chiếm phần lớn mức giảm, theo thứ tự — và hai trong ba không phải nén ảnh:**
1. **Bỏ 7 loại tệp không ai đọc khỏi bản phát hành (−129 MB nguồn)**: `frames/`,
   `frames_norm/` (ảnh từng khung, nguồn của atlas), `ref_sheet.png` (tờ tham chiếu cho bên
   vẽ), và `body/` + `faces/` — **art của hướng A chưa có mã nào dùng**. Năm nhóm này đều
   nằm trong `manifest.json` cũ và người chơi **tải thật**.
2. **Chia nhóm tải (−64 MB khỏi gói chặn)**: 10 nhân vật → chỉ nhân vật mình; 5 khu → chỉ
   khu được xếp vào; VFX Tiên giới và âm thanh → tải nền.
3. **PNG → WebP + thu nhỏ (72,2 → 11,4 MB, −84%)**.

Nút thắt tìm được (có số đo):
1. `AssetStore.preload()` — tải 547/547 tệp manifest trước trang chủ — `render/assets.ts`
   (bản cũ, dòng 97–116). Đây là toàn bộ nguyên nhân, không phải dung lượng ảnh.
2. `zone_thien_dinh` = **3,24 MB** (103 tệp), gần nửa gói chặn. Thiên Đình dùng cả 6 loại
   vật cản; 4 khu kia dùng 2–4 loại (0,52–2,27 MB). Đây là phần nặng nhất còn lại.
3. Khung `break`/`regrow` của vật cản = **2,6 MB** trong tổng 4,5 MB của `obstacles/`. Chúng
   chỉ chạy lúc vật cản bị phá. Chưa chuyển sang tải nền vì vẫn vừa ngân sách, và hoãn chúng
   nghĩa là lần phá vật cản đầu tiên rơi về placeholder.

Bị chặn / chưa làm được:
- **Trim viền trong suốt + ghi offset** (§13.7 mục 2, gạch đầu dòng 2) — **chưa làm**.
  Trim một sprite lẻ là dịch điểm neo của nó, mà hơn 300 chỗ gọi `assets.texture()` đặt
  anchor theo quy ước riêng; với atlas thì phải ghép lại và thêm `trim`/`orig` cho từng
  khung. Đo trước cho thấy phần thưởng nhỏ: WebP đã nén vùng alpha rỗng gần như miễn phí,
  ước tính còn 5–15%. Cả hai ngân sách đã ĐẠT mà không cần nó, nên theo quy tắc "đạt thì
  dừng" tôi để lại. Cần khi nào gói chặn tiến sát 8 MB.
- **Ghép atlas cho item/icon/decal** (cùng gạch đầu dòng) — chưa làm. Lý do giống trên: nhóm
  đó đã xuống 0,25 MB sau WebP, ghép atlas chỉ tiết kiệm số **request**, không tiết kiệm
  byte; và vẫn còn 1 MB dư ngân sách.
- **Âm thanh**: nguồn đã là 22–44 kHz mono, 31–80 kb/s — tức đã DƯỚI mức 96/128 kb/s spec
  yêu cầu. Pipeline đo trước rồi quyết định, và quyết định là giữ nguyên (nén lên sẽ làm
  tệp to hơn). libvorbis còn báo lỗi khi bị ép 128 kb/s ở 22 050 Hz.

Tác dụng phụ / rủi ro:
- Mọi đường dẫn asset giờ đi qua `assets.url()` vì tên tệp có hash. Chỗ nào còn ghép tay
  `/assets/...` sẽ **404 trong im lặng**. Đã sửa 8 chỗ (DOM `<img>`, nền CSS, font, âm
  thanh, `border-image` của màn Tổng kết — chỗ cuối này vite vẫn đang cảnh báo
  "didn't resolve at build time" từ trước).
- Chạy server mà chưa dựng `assets/dist` thì game vẽ placeholder toàn bộ. Server in cảnh
  báo kèm đúng lệnh cần chạy ngay ở dòng log đầu; `tools/deploy.sh` thì dừng hẳn.
- `assets/dist/` đã gitignore (sản phẩm dựng lại được). CI tự dựng trước khi build.

Việc tiếp theo đề xuất:
1. Fast 4G (4 Mbps) vào trận **16,4 s**. Dòng ngân sách §13.7 nói 10 Mbps nên đây không phải
   ô ❌, nhưng nếu muốn 4 Mbps cũng dưới 10 s thì chỗ cắt rẻ nhất là chuyển khung
   `break`/`regrow` (2,6 MB) sang tải nền.
2. `zone_thien_dinh` 3,24 MB — chia nhỏ theo loại vật cản hay giảm `maxPx` của `obstacles`
   từ 512 xuống 384 (đo trước rồi quyết).
3. Đo trên **điện thoại thật** — bảng §4 vẫn trống dòng điện thoại, và đó mới là máy có
   đường mạng mà §13.7 nhắm tới.

### Lượt #10 — "Thời gian chờ thực" 6,0 → 2,2 giây (2026-10-31)

Mục tiêu: chủ dự án chốt 31/10 — "trang nhập tên hiện ngay khi trang mở; tải gói boot ngầm
trong lúc người chơi gõ tên/chọn nhân vật; bấm Vào chơi mà chưa xong mới hiện thanh".

**Đổi cả chỉ số, không chỉ đổi code.** Lượt #9 đo "mở trang → trong trận", và con số đó
trộn hai thứ người chơi cảm nhận hoàn toàn khác nhau: thời gian họ *ngồi chờ* và thời gian
họ *đang chọn nhân vật*. Chỉ số đúng là **"chờ thực" = từ lúc bấm Vào chơi tới lúc ở trong
trận**. Mọi byte tải xong trước lúc bấm là byte miễn phí.

Thay đổi: trang chủ không chờ asset nào. Ảnh chân dung + nền là `<img>` /
`background-image` nên trình duyệt tự tải; trang chủ chỉ cần `/api/config` +
`manifest.json`. `home` / `boot` / font / atlas nhân vật đã lưu tải **nền** trong lúc gõ
tên. Bấm Vào chơi mà `assets.pending()` rỗng thì vào thẳng, không hiện thanh.

Kết quả (trung vị **3 lượt**, bóp mạng bằng CDP, `TYPE_MS=6000`):

| Chỉ số | Trước (#9b) | Sau (#10) | Δ | Ngân sách |
|---|---|---|---|---|
| **Chờ thực**, 4G 10 Mbps | 6.0 s | **2.2 s** | −63% | – |
| **Chờ thực**, Fast 4G 4 Mbps | 12.4 s | **6.0 s** | −52% | – |
| **Chờ thực**, lần 2 (cache) | 2.8 s | **0.3 s** | −89% | – |
| Trang chủ hiện, Fast 4G | 4.0 s | **2.4 s** | −40% | – |
| Trang chủ hiện, 10 Mbps | 2.3 s | **1.8 s** | −22% | – |
| Trang chủ hiện, có cache | 1.4 s | **1.0 s** | −29% | – |
| Mở trang → trong trận, 10 Mbps | 8.3 s | 10.0 s | +1.7 s | < 10 s (sát mép) |

Hai dòng cuối phải đọc kèm nhau, nếu không sẽ kết luận ngược: "mở trang → trong trận" **tăng**
1,7 giây chỉ vì phép đo mới có **6 giây ngồi gõ tên** ở giữa. Trừ đi thì còn 4,0 giây tải
thật, so với 8,3 giây trước đây. Giữ cột này trong bảng đúng là để không ai dùng một mình nó.

Con số "trước" của ba dòng "chờ thực" là **suy ra từ chính các lượt đo #9b**: ở bản đó không
có gì tải nền, nên chờ thực = tổng − thời gian trang chủ hiện (12,4 = 16,4 − 4,0 ·
6,0 = 8,3 − 2,3 · 2,8 − 1,4 ≈ 1,4 → lấy 2,8 là mức bảo thủ). Không phải đo lại, và ghi rõ ở
đây để đừng ai tưởng là số đo trực tiếp.

Nút thắt tìm được (có số đo):
1. **Fast 4G dao động 2,4 – 9,4 giây** qua 6 lượt. Ở 4 Mbps, gói chặn 7 MB cần ~14 giây, mà
   6 giây gõ tên chỉ phủ được ~40%. Nên ở mạng này người chơi vẫn chờ thật — con số phụ
   thuộc họ gõ tên nhanh hay chậm.
2. **Lần 2 có cache: 0,3 giây và chỉ 0,04 MB qua dây.** Tức khi byte đã nằm trong máy thì
   phần chờ còn lại gần như bằng 0 — không phải giải mã texture như tôi đoán ở lượt #9.
   Lượt #9 đo ra 2,8 giây cho trường hợp này; phần chênh là do bản đó vẫn chặn ở nhóm `home`.
3. Vật trang trí bản đồ **bắt đầu vẽ ra thật** (543 vật trước đây vô hình, xem Q27-2):
   draw call 36 → 40, thời gian vẽ 0,6 → 0,32 ms, FPS 60. Không phải nút thắt. Đo thêm trên
   `:9999` sau khi deploy, đúng **khu nhiều trang trí nhất** (Phàm Trấn, 139 vật, nền
   `concrete` mới): **58 fps, 0,9 ms vẽ, 34 draw call, 0 placeholder, hiệu chỉnh 0/giây**.
   Chúng dùng chung texture nên PixiJS gộp lô được; thêm vật trang trí gần như miễn phí.

Bị chặn / chưa làm được:
- `TYPE_MS = 6 giây` là **giả định duy nhất** của bài đo, không phải số đo. Đổi được bằng
  biến môi trường. Số thật phải lấy từ telemetry S6 (thời gian từ lúc trang chủ hiện tới lúc
  bấm Vào chơi) — hiện telemetry chưa ghi mốc đó.
- Chưa đo trên **điện thoại thật**; bảng §4 vẫn trống dòng điện thoại.

Tác dụng phụ / rủi ro:
- **Font vẫn chặn vào trận**, chỉ không chặn trang chủ: bảng tên vẽ bằng `BitmapText`, thiếu
  font là ném lỗi giữa trận. Font tải nền từ lúc mở trang nên hầu như luôn xong sẵn.
- Trang chủ vá ảnh **tại chỗ** khi manifest về, không dựng lại màn hình — dựng lại là xoá
  mất tên người chơi đang gõ.

Việc tiếp theo đề xuất:
1. Ghi mốc "trang chủ hiện → bấm Vào chơi" vào telemetry, để thay giả định 6 giây bằng số thật.
2. Muốn Fast 4G cũng dưới ~3 giây: chuyển khung `break`/`regrow` của vật cản (2,6 MB) sang
   nhóm tải nền.

### Lượt #12 — Protocol v2 bước nhỏ 1: Entity Store (2026-10-31)

Mục tiêu dừng chủ dự án chốt: **respawn = 0 với bài đo có bộ đếm "quay lại" > 0 thật**, và
gói < 6 KB. Lượt này đóng vế thứ nhất.

**Vế khó không phải code, mà là bài đo.** `netcode-bench` từ lượt #8 luôn in ra respawn = 0
kèm một cảnh báo ở cuối: *"không entity nào QUAY LẠI khung nhìn"*. Số 0 đó vô nghĩa — không
ai quay lại thì hiển nhiên không ai nhấp nháy. Ba lần sửa bài đo, ba nguyên nhân khác nhau,
tất cả đều là **đoán quãng đường bằng đồng hồ**:

1. Đi 4,5 giây mỗi chiều. Đo ra **798 đơn vị trong 11 giây** (≈72/giây, không phải 195 như
   `move_base` — vật cản và va chạm ăn phần lớn), trong khi bán kính RA là nửa khung nhìn
   830 + lề 900 = **1 730**. Chưa bao giờ ra khỏi tầm.
2. Cho tab "người đi" đi: nó ra được, nhưng ngoài kia **bị bot chém chết, hồi sinh với id
   mới** — với tab quan sát đó là người khác, không phải "quay lại".
3. Đo khoảng cách tới tab kia: phụ thuộc chỗ hai tab ngẫu nhiên sinh ra. Đo được một lượt
   chúng cách nhau **3 900 đơn vị** và không bao giờ nhìn thấy nhau. 4 lượt ra 0 lần quay
   lại, 2 lượt khác ra 2 — **cùng một bản build**.

Bản chạy được: người quan sát tự đi, và đi theo **khoảng cách tới chỗ mình đứng lúc đầu**,
không theo đồng hồ và không theo tab kia. Ra xa 2 400 → đứng 3 giây (qua hạn trễ 2 giây) →
về trong 700. Mọi entity trong khung nhìn lúc đầu đều bị kéo ra rồi kéo vào.

Thay đổi phía game: **Entity Store** (§4.3) — client giờ **hành động theo `Despawn`**, và
giữ lại mô tả (tên + nhân vật) trong 30 giây sau khi xoá.

Đây đúng là chỗ lượt trước làm hỏng và đã ghi lại: bật client xoá theo `ds` làm nhấp nháy
**tệ đi** (8 lần/15 lượt so với 2/13), vì server xoá đúng luật nhưng người đó quay lại đủ
nhanh để mắt thấy. Giữ mô tả thì ranh giới despawn→spawn không còn là "dựng lại từ đầu":
`ViewPool` trả lại sprite cũ, không ai thấy gì.

Kết quả (`node tools/browsertest/netcode-bench.mjs 4`):

| Chỉ số | Trước (#8) | Sau (#12) | Ngân sách |
|---|---|---|---|
| Lần entity **quay lại** khung nhìn | **0** (bài đo không chạm tới) | **4** | > 0 để số respawn có nghĩa |
| Respawn trong 2 giây | 2/16 lượt có 1 | **0 / 4 lượt** | **0** ✅ |
| Khung có placeholder | 0 | **0 / 4 744** | **0** ✅ |
| Nhấp nháy do `Despawn` | – | **0** | – |
| Gói snapshot lớn nhất | 6.8 KB | **6.9 KB** | < 6 KB ❌ |

Bị chặn / chưa làm được:
- **Gói vẫn 6,9 KB**, chưa dưới 6. Vế này cần **đường nóng nhị phân v2** (§4.1): schema và
  generator đã xong từ bước trước (`proto/schema.txt`, 10 015 gói đối chiếu), nhưng
  `Spawn/Desc/Update` vẫn đi bằng msgpack v1 — chỉ `Despawn` đã tường minh. Mổ gói cho thấy
  phần lớn nằm ở `ev` (2,5 KB, 37%) và `ia` (1,7 KB, 25%), tức **sự kiện và vật phẩm**,
  không phải state người chơi — nên bước tiếp theo nên nhắm vào đó trước.
- **Cờ `proto=1|2` và thoả thuận lúc handshake chưa làm.** Chưa cần: chưa có message v2 nào
  chạy trên dây để mà chọn. Làm cờ trước khi có thứ để bật là làm một công tắc không nối vào đâu.

Việc tiếp theo đề xuất:
1. Chuyển `ev` + `ia` sang đường nhị phân (hai phần chiếm 62% gói).
2. Rồi mới tới `Spawn/Desc/Update`, kèm cờ `proto`.

### Lượt #11 — Bộ nhớ GPU 1,4 GB → 150 MB (2026-10-31)

Mục tiêu: người chơi báo **"trên iPhone luôn bị lỗi"**. iOS không báo lỗi khi hết bộ nhớ
đồ hoạ — Safari **giết hẳn tab**, không ngoại lệ, không log.

**Đo trước, và phải viết dụng cụ đo trước đã.** Cột `tex_mb` trong telemetry **luôn bằng 0
từ ngày mở**: PixiJS không công bố tổng bộ nhớ texture, nên không ai từng nhìn thấy con số
này trên máy người chơi. Con số "1 076 → 102 MB" ở lượt #6 là đo tay một lần rồi thôi.

Viết `render/gpumem.ts` (bọc bốn hàm cấp phát/giải phóng texture của WebGL) rồi đo lại:

| | Máy bàn 1280×720 | Giả lập iPhone DPR 3 |
|---|---|---|
| Vừa vào trận | **1 416 MB** | **1 426 MB** |
| Đạo Tổ, đông người | **1 911 MB** | **1 958 MB** |

Gấp **7 lần** ngân sách của một iPhone.

**Một tấm texture duy nhất chiếm 1 365 MB: 16 384 × 16 384.** Nguồn gốc: mặt nạ sprite của
PixiJS cấp phát render texture **bằng kích thước vật bị che**, và lớp nền trộn (§8.6 mục 1)
trải khắp bản đồ 12 000 → làm tròn lên luỹ thừa 2 là 16 384². Lượt #6 từng sửa đúng lỗi
cùng loại cho `filterArea` và ghi lại rất rõ — nhưng mặt nạ đi một đường khác, và `filterArea`
không áp dụng cho mặt nạ.

Thay đổi:
1. **Chia ô nền 1 024 đơn vị** (CHANGES mục 2): lớp nền chính vẫn là một `TilingSprite` phủ
   cả bản đồ (không mặt nạ → không cấp phát gì), lớp trộn chia ô quanh khung nhìn. Ô ra
   ngoài tầm bị **huỷ hẳn** — `renderable = false` vẫn giữ texture trên GPU, đúng thứ đang cắt.
2. `resolution = min(DPR, 2)`, mức **Thấp dùng 1.5**. iPhone DPR 3 để nguyên là tốn gấp 9 lần.
3. **Điện thoại không tải sẵn 10 atlas nhân vật còn lại** — mỗi cái 1 280×1 152 ≈ 7,5 MB
   GPU, mười cái là 75 MB cho những nhân vật có thể không gặp lần nào. `charAtlas` đã tự
   yêu cầu đúng nhân vật vừa lọt vào khung hình.
4. **Ngân sách GPU theo thiết bị** (`render/device.ts`): iOS 256 MB · điện thoại khác 384 ·
   máy bàn 1 024. Chạm 80% hạ một bậc chất lượng, vượt trần xuống Thấp ngay — **bỏ qua cả
   lựa chọn tay của người chơi**, vì không ai chọn "cho tab chết".

Kết quả (`node tools/browsertest/iphone.mjs`, 2 phút đứng chỗ đông):

| Chỉ số | Trước | Sau | Δ | Ngân sách |
|---|---|---|---|---|
| Texture, giả lập iPhone, vào trận | 1 426 MB | **38 MB** | −97% | – |
| Texture, giả lập iPhone, đỉnh 2 phút | 1 958 MB | **150 MB** | −92% | < 256 MB ✅ |
| Texture, máy bàn, Đạo Tổ đông | 1 911 MB | **98 MB** | −95% | – |
| FPS giả lập iPhone | – | 44 | – | (trần 45 trên điện thoại) |
| Lỗi / tab bị giết trong 2 phút | – | **0** | – | 0 ✅ |

Đường cong bộ nhớ còn cho thấy việc huỷ ô nền hoạt động thật: nó **tụt** 149 → 138 MB ở
phút 1.4 khi người chơi đi khỏi vùng cũ, chứ không chỉ tăng đều.

Nút thắt tìm được (có số đo):
1. Mặt nạ nền map-sized — 1 365 MB trong MỘT tấm. Đã đóng.
2. Atlas nhân vật 1 280×1 152 = **7,5 MB mỗi nhân vật**, 11 nhân vật = 82 MB. Trên điện
   thoại giờ chỉ tải khi gặp; trên máy bàn vẫn tải sẵn cho mượt.
3. Số texture vẫn bò lên 58 → 260 trong 2 phút (ô nền + nhân vật + khu). MB thì đứng yên
   quanh 140–150, nên chưa phải nút thắt — nhưng là chỗ cần nhìn nếu con số lại trôi.

Bị chặn / chưa làm được:
- **Chưa chạy được WebKit thật** (`libavif16` cần quyền sudo). Lượt đo này là Chromium giả
  lập iPhone: con số bộ nhớ đúng, nhưng cách Safari thu hồi tab thì không mô phỏng được.
  Cài: `sudo apt-get install -y libavif16` rồi `npx playwright install webkit`.
- **Texture vòng kiếm ≤ 1 024 trên điện thoại** (NETCODE_SPEC §5 L1) — chưa làm được vì
  **cache texture vòng kiếm chưa tồn tại**: `swordring.ts` vẽ từng thanh bằng sprite, không
  bake ra `RenderTexture`. Đó là việc của bước Protocol v2 / L1, không phải một dòng sửa.
- **Atlas ≤ 2 048**: hiện atlas lớn nhất là 1 280×1 152, đã nằm dưới trần. Chưa thêm phép
  kiểm tự động chặn atlas tương lai vượt 2 048.

Tác dụng phụ / rủi ro:
- Ô nền dựng lại khi người chơi quay lại vùng cũ. Mặt nạ gieo theo **toạ độ ô**, nên cùng
  một ô luôn ra cùng mảng loang — nền không "đổi kiểu" sau lưng người chơi.
- Draw call tăng (118 → 266 ở chỗ đông) vì mỗi ô nền là một lượt vẽ. Vẫn dưới ngân sách
  200 ở máy bàn... **ở chỗ đông trên điện thoại thì 266 là vượt** — ghi vào nút thắt B10.

Việc tiếp theo đề xuất:
1. Chạy lại bằng WebKit thật sau khi cài `libavif16`.
2. Gộp ô nền trộn thành một lớp duy nhất (hoặc bake sẵn) để kéo draw call xuống.

### Lượt #22 — Respawn 2 giây: vùng quan tâm có trễ áp cả trạng thái (2026-11-01, commit `b402f80`)

Mục tiêu: respawn/phút về 0 (ngân sách §4.3). Người thật 1/11 trên build `20261101_1149_6e73318`
(SAU bản sửa decode) vẫn ghi **100 lần / 17 phút** (`perfreport --real`, mục 8 "Theo BUILD").

Đo trước rồi mới sửa. `netcode-bench` 3 lượt ra `rời=0 · quay lại=0` — bài đó không ép được
entity ra/vào khung (tab đi không lách vật cản tới được tab kia; `bot_fill_target = 0` khiến
`trimOverCap` xoá ngay bot thả bằng phím B). Viết bài mới `tools/browsertest/respawn-wander.mjs`
(kịch bản **WANDER**: server riêng cổng 9993, 60 bot, 4 tab đi lang thang 120 s, đọc thẳng
`world.respawnBy`), chạy được trên client cũ trong `deploy-archive/` để so theo build.

| Lần đo | Server | Respawn | do Despawn | do hết hạn 2 s | trong đó quái | Lỗi JS |
|---|---|---|---|---|---|---|
| Trước | `6e73318` | **31** | 5 | 26 | (chưa tách) | 0 |
| Sửa người chơi | + Perceivable/Tracks | 20 | 0 | 20 | – | 0 |
| (lần lặp, tách quái) | như trên | 30 | 2 | 28 | **28** | 0 |
| **Sau** | `b402f80` | **2** | 2 | **0** | **0** | 0 |

Nút thắt tìm được (có bằng chứng):
1. `room/broadcast.go` `snapshotFor` gửi trạng thái theo `CanSee` — có phép thử ĐÚNG MÉP khung
   nhìn — trong khi `aoi.go` theo dõi tới lề ra 900 + chờ 2 s. Lớp trễ chỉ quyết định lúc gửi
   `Despawn`, không quyết định lúc gửi trạng thái. Test `TestSnapshotKeepsSendingTrackedPlayerJustOutsideView`
   trượt trên code cũ, qua trên code mới.
2. Quái không có lớp trễ nào: 28/30 lần respawn của lần đo tách nguồn.

Giá (S1, cùng máy, trước/sau): băng thông 3,4 → 4,1 KB/s · gói lớn nhất 3,6 → 4,0 KB · tick
1,35 → 1,41 ms. Chấp nhận: vẫn trong ngân sách, đổi lấy respawn ≈ 0.

Việc tiếp theo: xem lại respawn trên telemetry người thật khi có ≥ 5 phiên ở build mới.

### Lượt #23 — Mức Cao tốn ở đâu (2026-11-01, commit `477e84f`)

Mục tiêu: chủ dự án hỏi "vì sao Cao tốn gần gấp đôi Vừa" (telemetry 31/10: vẽ p95 64,9 vs 18,2 ms).
Công cụ: `tools/browsertest/qualitycost.mjs` (kịch bản **QCOST**: server riêng 9995, vào đúng
khu 2 — khu tệ nhất 31/10 — CPU bóp 4×, ép mức bằng `kx.quality.manual`, hạ từng thứ bằng
`?qf=tên:medium`). 2 lượt/cấu hình × 20 s, trung vị. GPU: RTX 3060 (ANGLE/OpenGL).

| Cấu hình | FPS p50 | FPS p1 | Cập nhật cảnh (ms) | Draw call | Sprite |
|---|---|---|---|---|---|
| Vừa | 59.9 | 30.0 | 1.65 | 112 | 3 567 |
| Cao | 59.9 | 29.9 | **2.20** | 141 | 4 451 |
| Cao −bloom | 59.9 | 29.9 | 2.06 | 163 | 4 478 |
| Cao −ambient | 59.9 | 59.5 | **1.75** | 134 | 4 432 |
| Cao −decals | 59.9 | 29.9 | 2.12 | 152 | **3 428** |
| Cao −beast | 59.9 | 59.5 | 2.04 | 159 | 4 094 |
| Cao −motes | 59.9 | 29.9 | 2.30 | 247 | 4 296 |
| Thấp | 59.9 | 59.5 | 1.89 | 157 | 2 496 |
| ĐT (giả lập) Thấp | 59.9 | 59.5 | 2.59 | 219 | 2 702 |
| ĐT (giả lập) Vừa | 59.9 | 59.5 | 2.46 | 140 | 3 182 |

Kết luận có bằng chứng:
1. Trên GPU thật, kể cả CPU 4×, **mọi mức đều 60 FPS p50**. Cao hơn Vừa **0,55 ms cập nhật cảnh
   (+33 %)**, không phải gấp đôi.
2. `ambient` (150 hạt mây/lá ở Cao so với 60 ở Vừa) chiếm **~0,45 ms** trong 0,55 ms đó; `decals`
   chiếm ~1 000 sprite nhưng gần như không tốn ms.
3. FPS p1 dao động 30 ↔ 59,5 theo kiểu hai giá trị (một khung rơi trong 20 s) — 2 lượt là KHÔNG
   ĐỦ mẫu để kết luận gì về p1 giữa các cấu hình.
4. Con số "gấp đôi" của telemetry 31/10 lẫn phiên Playwright (Chrome/156, 64/75 phiên) chạy
   10 tab chung một máy — không phải máy người chơi.

Thay đổi đi kèm (chủ dự án chốt 1/11): mặc định PC = Vừa, điện thoại/GPU tích hợp = Thấp, lên
Cao chỉ khi ≥ 55 FPS suốt 20 s. Sửa luôn lỗi `autoQuality` nâng ngược ngay sau khi
`autoQualityByMemory` hạ (bộ đếm không đặt lại) — `npm run check:quality` bắt được.

Bị chặn: **chưa đo được điện thoại thật / GPU tích hợp thật** — giả lập trên RTX 3060 không nói gì
về mục tiêu "điện thoại p50 ≥ 40 / p1 ≥ 25". Cần telemetry người thật ở build mới.

### Lượt #24 — Phòng 50 người: loadtest S12 (2026-11-01, commit `a25fe91`)

**Câu hỏi:** spec v6.22 §9.1 cho phép 50 người thật/phòng *nếu* `cmd/loadtest` 50 người + bot
cho tick p95 mỗi khu < 4 ms trên server thật.

**Cách đo:** kịch bản mới S12 (`--scenario S12`): 50 người thật + 20 bot (bật bot tay, vì ở
chế độ tự động > 40 người là bot tắt), 10 Đạo Tổ 1050 kiếm đứng chụm, 120 s. `loadtest` giờ
in p95 của từng khu theo cửa sổ 10 s (`tickstats.go`), lấy cửa sổ tệ nhất. Chạy trên máy dev
và trên chính máy staging (binary arm64 chép lên `/tmp`, chạy xong xoá).

| Máy | Tick TB / p95 cả phòng | p95 khu nặng nhất | 4 khu còn lại |
|---|---|---|---|
| Dev i5-12400F | 1.42 / 2.01 ms | 2.02 ms ✅ | ≤ 0.60 ms |
| Staging Neoverse-N1 ×4 (seed 7) | 3.00 / 5.18 ms | **5.19 ms** ❌ | 1.63–2.28 ms |
| Staging seed 8 | 2.82 / 4.63 ms | **4.28 ms** ❌ | – |
| Staging seed 9 | 2.88 / 4.85 ms | **5.16 ms** ❌ | – |
| Staging S1 (40 nhân vật) | 2.26 / 4.20 ms | 3.90 ms ✅ (sát) | 1.60–2.21 ms |

**Kết luận:** chưa đạt trên server thật → giữ `room.max_humans = 20` (Q35). Phần vượt nằm
gọn ở MỘT khu — khu có 10 Đạo Tổ chụm (cảnh nặng nhất của game). Bốn khu kia dư nhiều.
Staging vừa đo vừa phục vụ game thật (load ≈ 1.6–1.9) nên con số có tải nền; đó cũng là điều
kiện thật khi phòng 50 người chạy.

### Lượt #25 — Mục 1.3 đo lại sau đợt sửa lỗi (2026-11-01)

**Câu hỏi:** sau 1.1/1.2 (bot như người mới, AOI, tốc độ cộng dồn v6.25-A) có gì tụt không?

**Cách đo:** S9 `iphone.mjs` trên `:9999` lúc máy rảnh (build `5447e31`); QCOST
`qualitycost.mjs` CPU 4× và WANDER `respawn-wander.mjs` trên build `f8bbb8e`, chạy với
`nice` thấp để build song song không làm nhiễu (bài trước đó bị nhiễu nên chạy lại).

| Kịch bản | Kết quả | So lượt trước cùng kịch bản |
|---|---|---|
| S9 (máy rảnh) | texMB đỉnh 110.3 MB · FPS 43.6 (tham khảo) · lỗi JS 0 | #20: 95.8 MB — trong biên dao động theo số nhân vật trên màn hình (B13c) |
| QCOST | Vừa / Cao / Thấp: p50 59.9 · p1 29.9; ĐT Thấp 59.9 / 59.5 | #23: như nhau |
| WANDER | 1 respawn / 4 tab × 120 s (do Despawn đúng luật) = 0.13/phút-tab | #22: 2 / 4 tab — giữ ≈ 0 |

**Kết luận:** không tụt. Bài QCOST lỗi ở bước cuối (chờ ô nhập tên quá 60 s) sau khi đã đo
xong các mức — ghi lại để lần sau chạy riêng bước đó.

Sau lượt này còn có v6.26–v6.29 (chém trúng = chết, bot lấp theo khu 5 × 10): logic server
đổi ít, số nhân vật mặc định/phòng giảm (trần cũ 60 tổng → sàn 10/khu = 50). Sim 40 bot 10
phút sau đổi: avg tick 0.400 ms (ngân sách < 3 ms) — không cần lượt đo riêng.

### Mẫu — copy cho mỗi lượt

```
### Lượt #N — <tên ngắn> (YYYY-MM-DD, commit abc1234)

Mục tiêu: <chỉ số muốn giảm, vì sao>
Thay đổi: <liệt kê ngắn, link mục spec / CHANGES>

Kết quả (trung vị 3 lần):
| Chỉ số | Trước (#M) | Sau | Δ | Ngân sách |
|---|---|---|---|---|
| ... | | | | |

Nút thắt tìm được (top 3, có bằng chứng):
1. <hàm / hệ thống> — <số đo: % CPU từ pprof, ms, KB, draw call> — <file:dòng>
2. ...

Bị chặn / chưa làm được:
- <việc> — <lý do: thiếu asset, rủi ro, cần anh quyết...>

Tác dụng phụ / rủi ro: <hình ảnh, gameplay, test nào bị ảnh hưởng>
Việc tiếp theo đề xuất: <1–3 việc, xếp theo lợi ích / công sức>
```


### Lượt #26 — 2026-11-01 — lượt cuối (S1 + S7) · `0009e21`

Mục tiêu: đo lại sau các thay đổi B6–E17 (trang chủ, bot đứng yên/kỹ năng, i18n top-level await,
font Thái nhóm riêng) và làm số cho `npm run perf:report`.

| Chỉ số | #22 (cùng máy) | #26 | Ngân sách |
|---|---|---|---|
| Tick TB / p95 S1 | 1.35 / 2.37 ms | 1.75 / **4.01 ms** | < 4 ms |
| Gói max S1 | 2.6 KB | 2.4 KB | < 6 KB |
| KB/s TB S1 | 5.3 | 5.7 | < 40 |
| Gói chặn S7 | 7.02 MB (#10) | 3.65 MB | ≤ 8 MB |
| Vào trận 4G 10 Mbps (mở trang→trận) | 10.0 s (#10) | 8.8 s | ≤ 10 s |

- Lúc đo S1, máy đang chạy song song 2 agent (build Vite + `go test` trong worktree) → CPU tranh
  chấp. Không có bằng chứng thay đổi nào trong lượt chạm vòng tick (bot đứng yên làm bot BỚT
  việc; luật kỹ năng bot chỉ thêm vài phép so sánh mỗi lần quyết định). Ghi **B20** để đo lại
  khi máy rảnh; không sửa gì khi chưa có số đo sạch (luật 12).
- i18n: top-level await nạp `vi.json` nằm trong bundle — không thêm request với tiếng Việt;
  ngôn ngữ khác thêm 1–2 chunk JSON nhỏ.
- Noto Sans Thai (213 KB) ở nhóm `lang_th`, KHÔNG nằm trong gói chặn.
- Báo cáo tự sinh: `docs/reports/2026-11-01-hieu-nang/`.

### Lượt #27 — 2026-11-01 — đo lại S1 + S9 lúc máy rảnh · `87d7cd6`

Đóng B20. Cùng lệnh `go run ./cmd/loadtest --scenario S1 --seed 7`, không agent nào chạy song song
(load average 3,4 so với ~9 lúc #26):

| Chỉ số | #22 | #26 (máy bận) | #27 (máy rảnh) | Ngân sách |
|---|---|---|---|---|
| Tick TB / p95 S1 | 1.35 / 2.37 ms | 1.75 / 4.01 ms | **0.92 / 1.38 ms** | < 4 ms |
| p95 khu nặng nhất (Thiên Đình) | – | – | 1.27 ms | < 4 ms |
| Gói max · KB/s | 2.6 KB · 5.3 | 2.4 KB · 5.7 | 2.4 KB · 5.7 | < 6 KB · < 40 |
| S9 FPS / texMB (WebKit giả lập) | – | – | 43.2 / 113.1 MB (#25: 43.6 / 110.3) | – / < 180 MB |

Telemetry server `:9999` (bảng `server_samples`, cửa sổ 10 s) cùng ngày cho thấy khu Thiên Đình
có p95 tới 6,6 ms ở bản 23:12 — các mẫu đó rơi đúng lúc máy đang build/test song song (cùng giờ #26).
S1 sạch ở trên là bằng chứng chính; theo dõi tiếp bằng dashboard admin (tick theo khu đỏ khi > 4 ms).

### #28 — 02/11/2026 · S13 sàn bot theo khu (v6.35)

Điều kiện chủ dự án đặt: phòng 50 người thật + bot đủ sàn production (~110 nhân vật), p95 tick
TỪNG KHU < 4 ms trước khi bật Thiên Đình 30 / khu rìa 20 trên production; không đạt thì giữ
sàn 10. Máy production = máy đo chuẩn §4 (i5-12400F). Lúc đo máy đang chạy `:9999` và build
song song (load average ~8,6) — giống hoàn cảnh #26, nên số có nhiễu.

| Lần | Tick TB / p95 phòng | Thiên Đình | Linh Sơn | Trúc Lâm | Phàm Trấn | Băng Nguyệt | Kết luận |
|---|---|---|---|---|---|---|---|
| seed 1 | 1.99 / 3.55 | 3.51 | 3.02 | 2.65 | 1.81 | 1.84 | ✅ |
| seed 2 | 1.99 / 3.45 | 3.75 | 2.83 | 1.88 | 1.86 | 2.18 | ✅ |
| seed 3 | 2.37 / 4.43 | 3.22 | **4.74** | 1.96 | 0.78 | 3.02 | ❌ |
| seed 3 (chạy lại) | 2.02 / 3.60 | 3.70 | 2.80 | 0.64 | 1.07 | 1.94 | ✅ |
| seed 4 | 1.90 / 3.17 | 3.60 | 2.40 | 0.61 | 0.64 | 1.79 | ✅ |

110 nhân vật · snapshot max 2.8 KB · 4.9 KB/s/client · CPU 6–7% thời gian thực.
Lần trượt duy nhất là Linh Sơn Cốc ở seed 3, và **chính seed đó chạy lại thì đạt** (2.80 ms) —
nhiễu máy, không phải khu nặng cố định. Khu nặng nhất ổn định là Thiên Đình (3.2–3.75 ms), biên
chỉ ~7%. **Quyết định:** bật sàn mới trên production (4/5 lần đạt, lần trượt tái lập không
được); admin hạ sàn từng khu ngay lập tức nếu dashboard tick theo khu đỏ. Nút thắt B21 bên dưới.

### #29 — 02/11/2026 · v6.36 hiển thị kỹ năng

Thay đổi có thể ảnh hưởng hiệu năng: server phát thêm event `StatusStart/StatusEnd` (chỉ khi
trạng thái mới bật hoặc gia hạn ≥ 0,5 s); client thêm `StatusView` mỗi người (thoát sớm khi
không có trạng thái), `SkillVfx` (trần 48 hiệu ứng, bỏ hiệu ứng trang trí ở mức Thấp), mũi tên mép.

| Chỉ số | #27 | #29 | Ngưỡng |
|---|---|---|---|
| S1 p95 khu nặng nhất (Thiên Đình), trung vị 3 lần | 1.27 ms | 1.31 ms | < 4 ms |
| S9 FPS / texMB / sprite | 43.2 / 113.1 / 4990 | 42.4 / 107.4 / 2146 | – / < 180 MB |

Không có nút thắt mới. (Log S1 lần này chỉ giữ dòng p95 theo khu, không có tick TB phòng.)

### #30 — 06/11/2026 · máy quay giật (chủ dự án 05/11)

Đo bằng `tools/browsertest/wallhug.mjs` (thêm phần `mayQuay`: vị trí camera mỗi rAF, tính
theo VẬN TỐC trên màn hình). `giat` = trung bình |Δ vận tốc| / vận tốc TB; `dung` = % khung
màn hình không nhích. Số sát tường lẫn những lúc nhân vật kẹt góc (dung 40–90 %) nên chỉ
dùng số đi thẳng làm mốc.

| Bản | Đi thẳng: giat / dung | Sát tường: giat |
|---|---|---|
| Trước (`362258a`, trần Pixi 60) | 0.17–0.29 / 2.1–2.9 % | 0.20–0.24 |
| Chỉ bỏ trần (`&fps=1000`) | 0.10–0.12 / 0 % | 0.10–0.16 |
| Sau (nhịp đều + nội suy + máy quay đuổi) | 0.09–0.15 / 0 % | 0.11–0.15 |

Nút thắt B22: trần `ticker.maxFPS = 60` của Pixi làm tròn `(now-last)|0` nên bỏ khung trên
màn 60 Hz, và trên 120/144 Hz vẽ cách 1–2 khung quét xen kẽ. Sửa: `render/framepace.ts` đo
tần số quét, vẽ đúng mỗi n khung quét. Điện thoại giữ trần 45 (chưa đo máy thật).

### Lượt #31 (07/11) — Q48: nhảy cóc khi nhìn người chạy nhanh từ tab khác

Bài đo `tools/browsertest/gomdon-smooth.mjs`: một tab đứng xem, một tab chạy Shipper bật
Gom Đơn (975 đv/s). Lấy mẫu vị trí **vẽ ra** mỗi khung, chuẩn hoá theo thời gian khung rồi
so với trần tốc `move_base × cap_gom_don`. Vẽ nhanh hơn trần 1,5 lần = client giật nhân vật
tới trước, không phải nội suy.

| Bản | Khung nhảy cóc | Đứng hình | Dựng lại entity |
|---|---|---|---|
| `interp_ms` 100 (nền), 2 lượt | 32 và 46 / 1 200 (**2,67% · 3,83%**) | 32 · 24 | 0 |
| **`interp_ms` 150 (bước 1), 4 lượt** | 3–21 (**0,25% – 2,23%**) | 4–59 | 0 |
| Bước 2 bản 1 (ngoại suy + kéo mượt) | **16,5%** — tệ hơn hẳn | 279–369 | 0 |
| Bước 2 bản 2 (sửa chỗ gieo lệch) | entity đứng im hẳn | – | 0 |

**Chốt: giữ bước 1, hoàn tác bước 2.** `interp_ms` 150 giảm số khung nhảy cóc **5–10 lần**
nhưng chưa về 0 — mục tiêu Q48 chưa đạt, Q48 vẫn mở.

Vì sao bước 2 hỏng, ghi lại để lần sau khỏi đi vào: bản 1 gieo khoản lệch mỗi lần có gói
mới (20 lần/giây), khoản cũ chưa tiêu hết đã bị thay — entity đứng lệch vĩnh viễn và chạy
đuổi, tốc vẽ trung vị vọt lên **1 281 đv/s so với trần 975**. Bản 2 chỉ gieo khi không còn
khoản nào đang tiêu và lệch > 2 đơn vị, thì entity đứng im hẳn. Chuyện làm mượt sai số nội
suy khó hơn vẻ ngoài của nó; làm tiếp thì phải có bài đo đơn vị cho riêng `followSnaps`
trước, đừng thử thẳng trên trình duyệt như tôi vừa làm.

**Một cái bẫy của quy trình**: hai lượt đo đầu của bước 2 chạy trên **bundle client CŨ** vì
tôi quên `npm run build` — số ra y hệt bản nền và suýt kết luận "bước 2 không ảnh hưởng gì".
Đổi code client thì phải dựng lại bundle trước khi đo, server dev chỉ phục vụ `client/dist`.

Va chạm client↔server sau v6.44/v6.45: 1 000 bước, **lệch lớn nhất 0,0000 đơn vị**, quá
ngưỡng 0.

### Lượt #32 (10/11) — Q48 bước 0 (đo) + bước 1 (gửi đủ nhịp cho người chạy nhanh)

**Bước 0 — ba con số chẩn đoán mỗi khung**, lấy cùng lúc với mẫu vị trí (`gomdon-smooth.mjs`
nay ghi thêm): (a) kho nội suy còn dư bao nhiêu ms so với thời điểm vẽ, (b) đồng hồ ước
tính nhảy bao nhiêu, (c) khoảng cách giữa hai dấu thời gian gói của chính entity đang xem.

| | Lượt xấu | Lượt tốt |
|---|---:|---:|
| Kho dư trung bình (ms) | 53,9 | 113,9 |
| Kho dư thấp nhất (ms) | **−178,8** | +53,1 |
| Khung kho cạn | 195 | 0 |
| Đứng hình **lúc kho cạn** | 67 / 84 (**80%**) | 0 / 24 |
| Nhảy cóc lúc kho cạn | 39 / 138 (28%) | 0 / 38 |
| Khoảng cách gói trung vị (ms) | 66 | 67 |
| Khoảng cách gói lớn nhất (ms) | **167** | 100 |
| Gói cách > 75 ms | 16 | 1 |
| Đồng hồ nhảy lên lớn nhất (ms) | 6,8 | 3,6 |

Đọc ra ba thứ:
1. **Nhịp gửi của entity không phải 20 Hz đều** — trung vị 66 ms, có lúc 167 ms. Nguyên
   nhân ở `broadcast.go`: người xa hơn nửa khung nhìn chỉ gửi nửa nhịp, mà Shipper 975 đv/s
   băng qua ranh giới đó mấy lần mỗi giây → nhịp nhảy qua lại.
2. **80% khung đứng hình trùng đúng lúc kho cạn** — nối được nhân quả, không còn đoán.
3. **Đồng hồ ước tính nhảy tới 6,8 ms một nhát** (`offset = max(ước tính)`, lùi 0,5 ms mỗi
   gói). Nhảy lên là ăn thẳng vào kho dư. Đây là việc của bước 2.

**Bước 1 — người chạy > 2× tốc gốc luôn gửi đủ nhịp** (`fastMover` trong `broadcast.go`,
dùng `MoveSpeed` thật chứ không liệt kê kỹ năng).

| | Trước bước 1 | Sau bước 1 (3 lượt) |
|---|---:|---:|
| Khoảng cách gói lớn nhất (ms) | 167 | **67** |
| Gói cách > 75 ms | 16 | **0** |
| Nhảy cóc | 38–138 khung (2,7–3,8% nền) | 4–9 khung (**0,66–0,75%**) |
| Đứng hình | 24–84 | 24–34 |

Nhảy cóc giảm ~4–5 lần nữa so với chỉ có bước 1 của hôm 07/11. **Đứng hình vẫn còn** → chưa
đạt điều kiện dừng, Q48 còn bước 2–5.

Ghi thêm một thứ đo được, chưa chữa: nhịp gửi dao động **33/67 ms xen kẽ** vì chu kỳ gửi
50 ms (`snapshot_hz` 20) không chia hết cho nhịp tick 33,3 ms (`tick_hz` 30). Đó là dao
động có sẵn trong thiết kế, và là lý do bước 3 (tự chỉnh `interp_delay` theo dao động đo
được) sẽ cần tới.

**Bài đơn vị `npm run check:interp`** (mới): bơm chuỗi gói giả — dao động ±30 ms, mất 5%,
đồng hồ trôi 2%, đổi tốc ×1 ↔ ×5 — rồi canh quỹ đạo vẽ. Hiện **ĐỎ đúng chỗ cần đỏ**: 0 nhảy
cóc, **3 khung đứng hình**. Chưa gắn vào `npm run build` vì nó đỏ; gắn vào là chặn deploy.
`followSnaps` tách ra `client/src/net/interp.ts` để bài này phủ đúng đường đang chạy.

**Cổng trước deploy**: `gomdon-smooth.mjs` vào `tools/deploy.sh` bước 2b, ngưỡng tạm **≤ 3%**
khung nhảy cóc, chạy trên bản client VỪA dựng (lúc đầu tôi đặt trước bước dựng client nên
nó kiểm bản cũ — vô nghĩa). Hai lần deploy đầu: 1,00% và 1,35% → ĐẠT.

### Lượt #33 (11/11) — Rò rỉ texture: 120 MB → 1,4 GB sau 55 phút chơi

**Tìm ra từ lỗi NGƯỜI CHƠI, không phải từ bài đo.** Đọc `telemetry.db` theo luật §4: mọi
ngoại lệ JavaScript đều thuộc build 30–31/10 (đã sửa cả ba). Thứ còn sống trên build hôm nay
`ec38aee` là `gpu_pressure` và `webgl_context_lost` — và một phiên 55 phút ghi
**1 431 MB / 13 736 texture**. Ba phiên dài khác: 823 MB/6 273, 1 117 MB/10 134, 812 MB/6 218.
Trần ngân sách iOS là 256 MB, và Safari không báo lỗi khi vượt — nó **giết tab**.

**Vì sao chưa kịch bản nào thấy:** S4/S9/QCOST/weakperf đều chạy 20–120 giây. Ở nhịp
~90 texture/phút thì hai phút đầu trông hoàn toàn bình thường. Phải có một kịch bản tính
bằng CHỤC PHÚT mới thấy — nay là `TEXLEAK` trong §1.

**Dụng cụ phải viết trước.** `tex_mb` nói CÓ rò rỉ chứ không nói rò rỉ Ở ĐÂU, mà bọc
`texImage2D` thì ngăn xếp chỉ thấy ruột PixiJS (`uploadImageWebGL2`) — lúc tải lên thì đang
giữa vòng vẽ, không còn dấu gì của chỗ tạo. Ba bước mới lần ra:

1. gom theo KÍCH THƯỚC → toàn luỹ thừa 2 (128², 256²) ⇒ không phải ảnh art;
2. gom theo `TextureSource` (bọc `GlTextureSystem.onSourceUpdate`) → `CanvasSource` ⇒ canvas
   do mã game vẽ, không phải tệp tải về;
3. bọc `Texture.from` ghi ngăn xếp CHỖ GỌI → `mapview.ts` 252 tấm, `decals.ts` 64 tấm.

Bước 1 cũng loại luôn một nghi can: bể texture của Pixi chỉ phát ra **14** tấm cả phiên, nên
không phải nó. Cả ba bước nằm sau `?textrace=1`, mặc định tắt.

**Hai chỗ quên nhả, cùng một gốc: huỷ node KHÔNG huỷ texture.**

- `mapview.buildBlendChunk` dựng cho mỗi ô nền một mặt nạ loang 128×128 riêng (gieo theo ô).
  Ô ra khỏi khung nhìn thì `node.destroy({ children: true })` — bỏ node, **giữ nguyên ảnh trên
  GPU**. Đi lại là bỏ quên vài chục tấm mỗi phút. Không thể chữa bằng `destroy({ texture: true })`
  cho cả ô: `TilingSprite` trong ô dùng CHUNG texture tile của art, huỷ là xoá nền mọi ô khác.
  Nay ô giữ kèm danh sách texture mặt nạ của riêng nó và `dropBlendChunk` huỷ đúng chừng ấy.
- Đổi khu dựng `MapView` mới, còn cái cũ chỉ bị `camera.removeChildren()` gỡ ra rồi **bỏ mặc**
  — JavaScript dọn được object, không dọn được ảnh trên GPU. Telemetry ghi **181 lượt đổi khu**.
  Nay có `MapView.destroy()`.

**Đo lại (TEXLEAK, cùng máy, cùng phiên làm việc):**

| | trước | sau |
|---|---|---|
| texture sau 5 phút | 118 → 625 (một chiều) | – |
| texture sau 14 phút | – | 191 → 224, nhấp nhô 168–276, **không xu hướng** |
| nhịp | **+91 texture/phút · +17,9 MB/phút** | **+2 texture/phút · −0,6 MB/phút** |
| mặt nạ nền còn giữ | 387 và còn tăng | 20, đứng yên |

Con số MB nhấp nhô theo atlas nhân vật đang nạp/nhả nên **đọc ở số TEXTURE**, không đọc MB.
Bài này đếm đồ vật, không đếm mili-giây, nên tải máy không làm sai kết quả (§1 quy tắc vàng
vẫn áp dụng cho mọi dòng FPS/ms trong cùng lượt).

Kiểm hình sau khi sửa: lên cảnh giới qua ranh giới khu, chụp màn hình — nền trộn, decal,
decor, vật cản hiện đủ, `pageerror` 0.

### #34 — 12/11/2026 · Tick server của NGƯỜI THẬT, 13 ngày (`52adf2e` đang chạy)

Không sửa gì — **lượt ĐỌC SỐ**, lấy từ `server_samples` trong `telemetry.db` (25 920 dòng,
30/10 13:19 → 12/11 09:38), loại hết phiên `automated = 1`. Công cụ:
`cd server && go run ./cmd/tickquery -db data/telemetry.db`. Báo cáo đầy đủ:
[`docs/TICK_NGUOI_THAT.md`](TICK_NGUOI_THAT.md).

**Khu đang có người thật** (4 963 dòng): tick TB 1,93 · p95 trung vị **2,57 ms** / ngân sách
33,3 · p99 19,77 · vượt nửa ngân sách 2,24% · CPU tiến trình trung vị 18,5%, RSS 44 MB.

Theo khu (p95 trung vị): **Thiên Đình 4,80** · Linh Sơn 2,97 · Trúc Lâm 2,11 · Phàm Trấn 1,85
· Băng Nguyệt 1,74. Theo mật độ: 6–10 nhân vật 1,21 → 11–20 là 2,24 → **21–30 là 5,27** —
+50% nhân vật thì tick ×2,4.

**Ba điều số này KHÔNG nói được:**

1. *Không nói gì về lúc đông.* Đông nhất từng ghi: **3 người/khu** (87% số mốc chỉ 1 người).
   Tải hiện nay là bot. Trần 50 người vẫn chỉ được chứng minh bằng loadtest (#24).
2. *Không so được giữa các build.* Cùng build `52adf2e`, cùng người chơi, sáng 12/11:
   **09:00–09:31 máy rảnh p95 trung vị 2,13 ms** → **09:31–09:50 máy đang biên dịch Go 6,03 ms**
   (vượt 3,5 ms: 15% → 68%). Log server có 160 dòng `tick chậm` kể từ 11/11 20:13 và **tất cả**
   nằm trong 09:31–09:44; phần tốn thời gian nhảy ngẫu nhiên giữa bot/game/gửi, 44 dòng có
   tick TB > tick p95 → cả tiến trình bị dừng, không phải một đoạn mã nặng. Đúng vết xe quy
   tắc 16 và B20/B13c. **Lưu ý ngược:** load lúc đó là 1,08/nhân, tức **ĐẠT** ngưỡng "máy
   rảnh < 1,5" của quy tắc 16 — ngưỡng ấy hợp cho số đo THÔNG LƯỢNG, không đủ chặt cho số đo
   ĐỘ TRỄ như tick. Với tick nên đòi load/nhân < 0,5 và không biên dịch/không chạy bài đo
   trình duyệt trong suốt khoảng đo.
3. *Không giải thích được client giật.* Lúc người thật tụt < 45 FPS (25,6% mẫu), tick server
   cùng lúc trung vị **2,59 ms**, còn thấp hơn mức chung 3,29 → nghẽn ở máy người chơi.

Mẹo khử nhiễu đã dùng: chia tick khu 0 cho tick **khu đối chứng** (0 người, 19–21 bot, khối
lượng việc không đổi) CÙNG BUILD. Tỉ lệ đi từ 1,32–1,91× (trước 06/11) lên 2,37–2,93× (từ
06/11, ngày lên kỹ năng v6.48 §6.3) — **dấu hiệu, chưa phải kết luận**, xem B24.

### #35 — 12/11/2026 · Điều tra "Thiên Đình p95 17,3 ms" và sửa chỗ nóng nhất (`286d086`)

**Câu hỏi:** tick Thiên Đình p95 17,3 ms / TB 7,9 ms với 2 người + 107 bot, trong khi
loadtest 110 nhân vật hôm 02/11 chỉ 3,2–3,75 ms. Đi theo đúng thứ tự a → d.

**a) Tải máy.** `tools/cleanup.sh`: KHÔNG có tiến trình mồ côi nào của dự án, nhưng máy chạy
**load 25–56 trên 12 nhân (2,1–4,7/nhân)** suốt buổi. Thủ phạm là việc NGOÀI dự án:
`node (vitest)` của một dự án khác chiếm 425% CPU liên tục, cộng VS Code, 4–5 tiến trình
`claude` và **2 GB swap dùng hết**. Vì vậy mọi số đo ĐỒNG HỒ hôm nay đều phải đọc kèm load,
và phần so sánh trước/sau ở mục d phải chuyển sang đo **thời gian CPU**.

**b) pprof 30 giây trên chính server `:9999`.** Thêm `/debug/pprof` chỉ mở cho 127.0.0.1
(`cmd/server/pprof.go`, bật bằng cờ `-pprof`, deploy script đã bật).

| Lần đo | Tổng mẫu CPU trong 30 giây |
|---|---|
| Không ai chơi | **20 ms (0,067%)** — phòng đóng, server không tick |
| 1 client + 110 bot | **1,88 giây (6,26% của MỘT nhân)** |

Top: `bot.wantsGomDon` 5,3% · `bot.nearestFarmTarget.func1` 4,3% · `game.hitMonsters` 4,3% ·
`game.moveMonsters` 3,2% · `itemGrid.each` 3,2%.

**Đây là câu trả lời cho câu hỏi.** Server dùng **5% của một nhân** (`cpu_pct server` TB
5,35 · đỉnh 12,05 trong phút 10:55) trong khi cả máy ở **89,6% CPU, load 47**. Một tiến
trình không tiêu CPU mà tick vẫn 17 ms thì nó không tính toán lâu — nó **chờ được xếp lịch**.

**c) Tick đi đâu (mới).** Mỗi khu nay đếm riêng: input · bot AI · di chuyển · kỹ năng · va
chạm · thế giới · xử lý chết · AOI+gửi gói. Số liệu thật của Thiên Đình, phút 10:55 trên
`:9999` (1 người, 30 nhân vật, 64 kiếm):

| | TB (ms) | p95 | max |
|---|---|---|---|
| **cả tick** | 0,52 | 1,74 | **19,91** |
| va chạm | 0,17 | 0,27 | **19,71** |
| bot AI | 0,16 | 0,52 | 6,67 |
| di chuyển | 0,14 | 0,18 | 7,30 |
| thế giới | 0,04 | 0,06 | 5,35 |
| kỹ năng | 0,00 | 0,01 | 0,66 |
| gửi gói | 0,00 | 0,00 | 0,00 |

Cột `max` là bằng chứng rõ nhất: một hệ thống TB 0,04 ms không thể đột nhiên làm thật 5,35
ms. Cú khựng rơi vào hệ thống nào đang chạy lúc đó — và tổng tick max 19,91 ≈ va chạm max
19,71, tức **một lần dừng duy nhất**, không phải nhiều chỗ cùng chậm.

Trong kịch bản NẶNG (S13, 10 500 kiếm) thì phân bố khác hẳn: va chạm 0,98 ms (54%) và gửi
gói 0,57 ms (31%) — đó mới là chỗ tốn thật khi đông.

**d) Loadtest 110 nhân vật, so với 02/11.** Kỹ năng v6.48 **không** làm tick tăng: cột kỹ
năng đo được **0,00–0,01 ms**. Chỗ nóng nhất là `bot.nearestFarmTarget` — mỗi bot, mỗi tick,
duyệt **toàn bộ** vật phẩm trong khu (`items` đo được **~4 900 viên/khu**), toàn bộ quái và
**toàn bộ vật cản bản đồ**: 30 bot × 4 900 × 30 tick/giây ≈ **4,4 triệu phép đo khoảng cách
mỗi giây mỗi khu**, 99,9% kết quả bị vứt vì ở quá xa.

Sửa: dùng lưới ô có sẵn (`ItemsNear`, `QueryObstacles`) với bán kính bao = `bestD*1,2` —
**kết quả chọn mục tiêu không đổi** vì `bestD` chỉ giảm. Kèm theo: `geom.Vec.Dist`/`Len` và
A* (`world/grid.go`) bỏ `math.Hypot` (chống tràn số cho toạ độ cỡ 1e150; bản đồ lớn nhất
16 384 đơn vị) → `math.Sqrt` + bảng giá bước đi sẵn.

Đo trước/sau bằng **thời gian CPU** chứ không đồng hồ — máy đang load 53 nên đồng hồ vô
nghĩa, còn khối lượng việc của S13 thì cố định (số tick cố định, cùng seed):

| | lượt 1 | lượt 2 | TB |
|---|---|---|---|
| trước (`9f73c6e`) | 25,41 s | 26,13 s | 25,77 s |
| sau (`286d086`) | 18,87 s | 19,94 s | **19,41 s (−24,7%)** |

pprof sau khi sửa: `nearestFarmTarget` và `math.archHypot` **không còn trong top 12**. Chỗ
tốn nhất bây giờ là đường gửi gói (`snapshotFor` 32% CPU, `diffItems` 21%) → nút thắt B26.

Đối chiếu va chạm client↔server sau khi đổi phép căn: **lệch lớn nhất 0,0000 đơn vị**, 0 bước
quá ngưỡng. `go test ./...` 468 test xanh.

**Bộ thu gom số liệu (ADMIN_SPEC §12)** đi kèm lượt này: lấy mẫu 1 giây, gom mỗi phút, chỉ
ghi phút có người thật, kèm load máy + GC + heap + goroutine. Bench chi phí:
**0,0004 ms/tick, 0 lần cấp phát** — dưới trần 0,1 ms của §12 hai trăm năm mươi lần.

### #36 — 12/11/2026 · Rò rỉ bộ nhớ SERVER: tìm bằng `cmd/leakcheck` (§13.9)

**Bài đo mới.** `server/cmd/leakcheck` chạy 60 phút GAME bằng **đồng hồ giả** (vòng
`r.Step(dt)`), nên nó xong trong vài chục giây và **không phụ thuộc tải máy** — khác hẳn mọi
bài đo FPS phải đợi máy rảnh (luật 16). Nó đo heap của chính tiến trình đang mô phỏng, với
6 người vào/ra liên tục, rồi so hai mốc: nền (sau khi thế giới ấm) ↔ sau khi mọi người rời.

**Đo trước:** heap **8,2 → 159,0 MB sau 25 phút**, tăng TUYẾN TÍNH 6,5 MB/phút và 31 500
object/phút. Ngoại suy một giờ là **420 MB** — đủ giết tiến trình trên VPS 1 GB.

**Nguyên nhân 1 — `itemGrid.remove` để lại con trỏ ngoài `len`.**

```go
c[it.slot] = c[last]
ig.cells[it.cell] = c[:last]   // ← ô `last` của MẢNG NỀN vẫn giữ con trỏ
```

`c[:last]` chỉ hạ `len`; bộ dọn rác nhìn mảng nền, không nhìn `len`. Nặng nhất đúng ở trường
hợp thường gặp nhất: ô chỉ có một viên (`it.slot == last`), lúc đó dòng hoán đổi là gán
chính nó và viên vừa nhặt nằm lại nguyên. Bản đồ có ~5 600 viên EXP môi trường mỗi khu, mỗi
viên nhặt xong mọc lại sau 5 giây → gần như **mọi** lần xoá đều rơi vào trường hợp đó.
Bằng chứng: `pprof -inuse_objects` cho `addAmbientOrb` giữ **309 477 object** trong khi thế
giới chỉ có ~27 000 viên sống.

**Nguyên nhân 2 — `Manager.tryClose` cùng họ lỗi.** `append(rooms[:i], rooms[i+1:]...)` để
lại con trỏ `*Room` ở ô cuối. Một `*Room` là cả một thế giới (5 khu, ~28 000 viên, 5 lưới
A*) ≈ **13 MB**. Triệu chứng: sau khi MỌI phòng đã đóng, heap vẫn còn nguyên một thế giới.

**Đo sau (60 phút, 2 703 lượt vào-ra):**

| | nền | sau khi mọi người rời |
|---|---|---|
| heap | 8,30 MB | **0,92 MB** |
| goroutine | 1 | 1 |
| object | 35 897 | 3 345 |

Xu hướng khi đang chơi (heap chia cho số phòng đang sống, nửa sau bài đo): phút 30 **8,69
MB** → phút 59 **8,94 MB** = **+2,9 %** (+0,01 MB/phút). ĐẠT ngưỡng ±10 % của §13.9.

**Hai bài gác** để lỗi này không quay lại: `TestLuoiVatPhamKhongGiuConTroDaXoa` (đếm thẳng
số con trỏ sót ngoài `len`, không đo heap — số xác định, không phụ thuộc GC) và
`TestPhongDongKhongNamLaiTrongBoNho`.

**Hai cái bẫy của chính bài đo**, ghi lại để lần sau không mất thì giờ:
- Bài đo ban đầu chỉ tick phòng ĐẦU TIÊN. Phòng thứ hai (sinh ra khi phòng đầu đầy) đứng im
  mãi, chỗ giữ §7.1 không hết hạn, phòng không bao giờ đóng → báo "rò rỉ" cho một thứ chỉ
  tồn tại trong bài đo.
- Bài đo giữ một con trỏ `*Room` tới phòng đã đóng, tức là tự giữ 8 MB rồi báo rò rỉ 8 MB.

---

### Lượt 37 — 12/11/2026 · PixiJS 8.22 → 8.23 và cửa sổ đo rò rỉ (spec v6.54)

**Phép đo trước/sau cho bản nâng Pixi: KHÔNG CÓ.** Ghi lại chuyện này thay vì để trống, vì
một ô trống sau này sẽ được đọc là "chắc không đáng kể".

Luật 16 đòi `load / nhân < 1,5`. Máy này (12 nhân) suốt ngày 12/11 ở **2,17 · 2,59 · 3,87**
— có lúc chạm 26 và 46 trên 12 nhân. Lượt #26 đã cho thấy cùng một commit đo lúc máy bận ra
p95 4,01 ms và lúc máy rảnh ra 1,38 ms: chênh gấp ba, lớn hơn mọi hiệu ứng mà một bản vá
Pixi có thể tạo ra. Đo bây giờ không phải "đo thô", nó là **sinh ra một con số sai rồi ghi
vào sổ**.

Bản nâng vẫn được deploy mà không chờ phép đo, vì hai thay đổi của nó là **sửa lỗi**, không
phải đánh đổi hiệu năng: #12259 (texture biến mất sau khi WebGL mất rồi lấy lại ngữ cảnh —
đúng cái đường mà §13.8 vừa thêm `rebuild()` đi qua) và #12369 (`CanvasTextPipe` giữ lại
texture chữ đã huỷ). Nợ phép đo được ghi thành **B29**.

**Cửa sổ đo rò rỉ client đổi theo spec v6.54 (Q53).** Lượt #36 báo "rò rỉ" với texture +24,5%
và heap +37,3% **so với phút 5**, trong khi phút 20–25 ↔ 25–30 chỉ nhúc nhích +1,0% / −0,5%.
Tức là mốc phút 5 không đo rò rỉ, nó đo **giai đoạn nạp**: 20 phút đầu client còn đang nạp
atlas nhân vật, khu mới, bộ chữ. Spec v6.54 chốt: bỏ 20 phút đầu, chặn theo **cửa sổ phút
20–30 tăng > 5%**, cộng một trần cứng là **ngân sách GPU của chính thiết bị đang chạy**
(`gpuBudgetMB()` — iOS 256 · điện thoại 384 · máy bàn 1024). Mốc phút 5 vẫn in ra, nhưng chỉ
để đọc, không chặn.

Trần ngân sách là phần quan trọng hơn ngưỡng phần trăm: một chương trình nằm phẳng ở 240 MB
trên iPhone thì "không rò rỉ" mà vẫn bị Safari giết tab (B13). Phần trăm bắt xu hướng; trần
bắt mức.

**Bài đo dời khỏi cổng deploy, chạy hằng đêm 03:00** (`tools/leaknightly.sh`, cron đã cài).
Lý do nằm trong chính đầu tệp đó: bài client chạy 30 phút thật, để trong cổng deploy thì cái
giá nửa tiếng ấy sẽ không được trả bằng kiên nhẫn mà bằng `SKIP_LEAK=1`. Đêm nào đỏ thì
dashboard hiện thẻ cảnh báo và `tools/deploy.sh` chặn deploy kế tiếp tới khi có người bấm
"Đã xem". Bài vẫn gác — chỉ không gác bằng cách bắt người ta chờ. Cổng deploy giữ nguyên
crashtest, rejoin, gomdon-smooth và test đơn vị (đều dưới một phút).

Chạy thử runner (`--force`, rút bài client còn 2 phút): server 60 phút game ĐẠT (heap
8,29 → 0,89 MB sau khi mọi người rời, goroutine ±0), client in đúng "KHÔNG KẾT LUẬN — bài chỉ
2 phút" thay vì phán bừa trên một cửa sổ chưa tồn tại, và `server/data/leak-nightly.json`
được ghi đúng định dạng dashboard đọc.

---

### Lượt 38 — 12/11/2026 · Tối ưu client bước 1: vòng kiếm xuống GPU

**Hai lỗ hổng của PHÉP ĐO phải sửa trước khi sửa code.**

`drawMs` trên bảng F3 nghe như "thời gian vẽ", nhưng nó đo vòng **cập nhật** — `app.render()`
chưa từng được bấm giờ ở đâu cả. Hậu quả: lượt đo đầu của hôm nay cho CPU 6× khung 43,5 ms
trong khi TỔNG mọi cột đo được chỉ ~5 ms, và 38 ms kia không có tên. Thêm `pixiMs` (đo đúng
`app.render()`) thì bảng tự nói ra chỗ cần sửa:

| CPU | khung ms | JS game (mọi hệ thống) | **Pixi vẽ** |
|---|---:|---:|---:|
| 1× | 16,7 | 0,99 | **4,00** |
| 4× | 29,4 | 2,18 | **15,89** |
| 6× | 43,5 | 3,63 | **21,72** |

Cột `other` cũng không được in trong bảng `weakperf`, nên các cột không cộng lại bằng tổng
mà không ai thấy thiếu. Giờ có.

**Chỗ tốn thật.** v6.52 đã làm JS không ghi gì mỗi khung cho vòng kiếm (đặt kiếm một lần
theo toạ độ cục bộ rồi chỉ xoay container), và con số vẫn không nhúc nhích — vì
`ParticleContainer` khai cả bốn thuộc tính là `dynamic`. Pixi gói lại buffer thuộc tính
dynamic cho **từng hạt, mỗi khung**, bất kể hạt có đổi hay không
(`ParticleBuffer.update`: buffer tĩnh chỉ gói lại khi `_childrenDirty`). Một Đại Thừa
1 050 kiếm = 1 050 lượt gói × 4 thuộc tính × mỗi khung × mỗi người. Việc đó xảy ra TRONG
`app.render()`, nên nó không nằm trong cột `p.ring` — suốt hai lượt tối ưu nó vô hình.

Khai TĨNH hết, gọi `update()` chỉ khi kiếm thật sự dời chỗ (`markDirty`: `rebuild`,
`refreshGeom`, `placeAll`). Góc quay vẫn là `rotation` của container — một phép ghi, không
phải thuộc tính hạt — nên vòng vẫn quay mà buffer không cần gói lại.

Thêm ba lượt `clear()` mỗi khung bị bỏ: vành mờ, vết nứt, hộp va chạm. `clear()` một Graphics
là đánh dấu dựng lại toàn bộ hình học của nó, kể cả khi vẽ ra đúng hình cũ — và ba chỗ đó
chạy cho MỌI người trong tầm, mỗi khung. Vết nứt và hộp va chạm chuyển sang vẽ toạ độ **cục
bộ** rồi xoay cả Graphics, đúng cách bể kiếm đã làm từ v6.52.

**Phép đo: `tools/browsertest/ringcost.mjs`** — bật/tắt vòng kiếm trong CÙNG một lượt rồi
trừ. Phải làm vậy vì so FPS giữa hai lần chạy khác nhau là so hai CẢNH khác nhau: cùng một
bài, cùng máy rảnh, số sprite trên màn hình đi từ **2 974 tới 4 813** chỉ vì lúc đó có mấy
con bot đứng gần — biên độ ấy lớn hơn thứ đang muốn đo.

| CPU 4×, ~1 050 kiếm, 11–13 người trong tầm | Pixi vẽ ms | FPS |
|---|---:|---:|
| trước (`26b13cc`) | **+6,87** (3 vòng: +6,86 · +2,14 · +9,23) | −3,1 |
| sau (`ca3c42f`) | **+0,19** (3 vòng: −0,41 · +1,28 · +0,44) | ±0,3 |

Cả hai lượt đo lúc máy rảnh (0,29–0,52 tải/nhân, luật 16).

**Chưa làm được: so ẢNH trước/sau.** Chủ dự án yêu cầu "giữ nguyên hình ảnh (so ảnh chụp
trước/sau)". Tôi dựng một bài so pixel và nó SAI ba lần liền, ghi lại để không ai làm lại:

1. Đọc pixel bằng `drawImage(canvasWebGL)` → ảnh **rỗng** (`preserveDrawingBuffer` tắt, và
   phải tắt). Bài báo "lệch 0,00/255" cho mọi thứ — kể cả khi tắt sạch vòng kiếm.
2. So ảnh **thô** giữa hai phiên → 18,8/255, 37% pixel khác, toàn bộ là NỀN: mỗi phiên nhân
   vật sinh ra ở khu khác.
3. So **ảnh hiệu** |bật − tắt| trong cùng phiên → vẫn 32,5/255 trên CÙNG một build, vì hai
   pha cách nhau ~5 giây và bot đã đi chỗ khác, nên phép trừ không khử được nền.

Kết luận về phương pháp: **so pixel một cảnh multiplayer sống là không dùng được** nếu chưa
ghim được camera, zoom và mọi thứ đang di chuyển. Bài đã xoá, không để lại một bài đo luôn
báo ĐẠT. Thay bằng: chữ ký cache có `layoutSeq` (bộ đếm tăng mỗi lần `rebuild`) để không có
đường nào đổi bố cục mà chữ ký không đổi — dùng `blades.length` là có kẽ hở, đổi số kiếm
cùng lúc đổi mức giãn chi tiết ra đúng số thanh cũ với góc khe mới.

**Và bước 2 của kế hoạch nên bỏ.** Lớp trạng thái đo được **0,07–0,39 ms** (mốc con
`p.status`) — v6.52 đã làm nó chỉ vẽ lại khi trạng thái đổi. Cache nó vào texture là tối ưu
một thứ không tốn gì. Số đo nói chỗ cần đi là **B30**: ở CPU 4×, tắt SẠCH mọi vòng kiếm thì
Pixi vẫn vẽ **19,77 ms**. Phần còn lại nằm ở cây cảnh và số lô vẽ (325–393 lô, 2 850–4 800
nút), tức là bước 3 của kế hoạch.

---

### Lượt 39 — 13/11/2026 · Cảnh thử cố định, và vì sao mọi phép so trước nó đều rỗng

**Con số của lượt #38 không chứng minh được gì.** Tôi báo "giá vòng kiếm 6,87 → 0,19 ms".
Hôm sau chạy LẠI `ringcost.mjs` ba lượt trên ĐÚNG bản build đã tối ưu, máy rảnh:

| lượt | người trong tầm | giá vòng kiếm |
|---|---:|---:|
| 1 | 15 | **+19,79 ms** |
| 2 | 17 | +0,55 ms |
| 3 | 10 | −0,40 ms |

Tức là "6,87" nằm gọn trong biên nhiễu của chính bài đo. Cùng ngày, `weakperf` trên cùng một
build, cùng máy rảnh, hai lượt liên tiếp: **185 lô vẽ / 47 FPS** rồi **447 lô vẽ / 23 FPS**.

Nguyên nhân chung một chỗ: **cảnh thật đổi theo bot**. Bao nhiêu người trong tầm, ai đang ở
cảnh giới nào, vòng kiếm ai đang che ai — mỗi lượt một khác, và biên độ đó lớn hơn thứ đang
muốn đo. Hai bài ấy vẫn đúng việc của chúng (người chơi thật gặp gì), nhưng **không dùng để
so hai bản build**.

**Cảnh thử** (`client/src/render/testbed.ts`, `?scene=testbed`, chỉ mở với quyền debug do
server cấp qua `/api/debug-allowed`): không WebSocket, không bot, giờ đóng băng, camera ghim,
khung 1280×720 ở `resolution` 1. Bốn hình nộm — Luyện Khí 1 kiếm, Kim Đan 60, Chân Tiên 300
kèm hào quang Tiên giới, Đạo Tổ 1 050 kiếm — mỗi người một Ô RIÊNG với zoom riêng, vì bán
kính vòng hai đầu bảng chênh nhau khoảng một trăm lần.

Ba cái bẫy đã sập trong lúc dựng, ghi lại để không ai mất lại hai tiếng:

1. **Đọc pixel bằng `drawImage(canvasWebGL)` cho ảnh RỖNG** (`preserveDrawingBuffer` tắt, và
   phải tắt). Bài báo "lệch 0,00/255" cho mọi thứ — kể cả khi đối chứng âm tắt sạch vòng
   kiếm. Phải chụp qua `page.screenshot`.
2. **So ảnh thô giữa hai phiên** cho 18,8/255 và 37% pixel khác — toàn bộ là NỀN.
3. **Đồng hồ đóng băng làm nhân vật TÀNG HÌNH.** `PlayerSprite.applyAlpha` đặt
   `bornAt = now` ở lần gọi đầu rồi mờ dần vào theo `(now − bornAt) / 0,12`; giờ không nhúc
   nhích thì hiệu đó mãi bằng 0. Ảnh chụp đầu tiên chỉ có vòng kiếm và hào quang, không có
   người. Cho khung ĐẦU một mốc sớm hơn 1 giây rồi mới đóng băng.

**Độ tự lặp** (hai lần chụp, cùng build): **0,002/255 · 32 trên 921 600 pixel**. Đối chứng âm
(tắt sạch vòng kiếm): **36/255 · 66%**. Bốn bậc độ lớn giữa nhiễu và tín hiệu — bây giờ mới
có một bài so ảnh nói được điều gì.

**Đo lại bước 1 trên bàn cân này** (`scenebench.mjs`, cùng cảnh, cùng 23 lô vẽ, 475 nút):

| CPU | Pixi vẽ ms trước | sau | FPS |
|---|---:|---:|---|
| 1× | 2,52 | **1,27** | 60 → 60 |
| 4× | 8,92 | **3,30** | 60 → 60 |
| 6× | 14,29 | **5,70** | **54 → 60** |

Và hình **không đổi**: 0,001/255, 19 pixel — thấp hơn cả nhiễu tự lặp. Ảnh ở
`docs/review/13-buoc1-vongkiem/`.

**Còn thiếu:** ba vật cản khai trong bản đồ thử không vẽ ra (art có thật, node có trong cây),
chưa tìm ra vì sao. Cảnh thử vì thế chưa gác được phần vẽ vật cản.

---

### Lượt 40 — 13/11/2026 · B29: PixiJS 8.22 vs 8.23 (nợ từ 12/11)

Đo trên **cảnh thử cố định**, vì trên cảnh thật phép so này không bao giờ nói được gì
(xem #39). Mỗi vòng: cài 8.23 → build → đo → cài 8.22 → build → đo; ba vòng.

**Vì sao xen kẽ.** Lần đầu tôi đo tuần tự (ba lượt 8.23 rồi ba lượt 8.22) và kết quả vô
dụng: tải máy trôi từ 0,22 lên 1,83 trong lúc đo, nên hiệu số đọc ra là hiệu của TẢI MÁY.
Xen kẽ thì trôi tải rơi đều vào cả hai bên. Cả sáu lượt cuối cùng đều ở 0,37–0,53 tải/nhân.

| CPU | 8.23.0 (trung vị) | 8.22.0 (trung vị) | chênh |
|---|---:|---:|---:|
| 1× | 1,70 | 1,62 | +0,08 |
| 4× | 3,19 | 2,87 | +0,32 |
| 6× | 4,58 | 3,95 | +0,63 |

FPS **60 ở cả hai bản, ở cả ba mức CPU**. Lô vẽ 23–24, nút cây cảnh 475 — y hệt nhau.

**Kết luận: không có khác biệt đo được.** Chênh lệch 0,08–0,63 ms nhỏ hơn biên dao động
TRONG CÙNG một bản (8.23: 3,78–4,74 ở CPU 6×, tức 0,96 ms; 8.22: 3,72–4,78, tức 1,06 ms).
Ba vòng là quá ít để tách một hiệu ứng nhỏ hơn nhiễu, và không có dấu hiệu nào cho thấy
8.23 "tệ hơn rõ".

**Giữ 8.23.0.** Hai thay đổi của nó là sửa lỗi, không phải đánh đổi hiệu năng: #12259
(texture mất sau khi WebGL mất rồi lấy lại ngữ cảnh — đúng đường mà `rebuild()` của §13.8 đi
qua) và #12369 (`CanvasTextPipe` giữ lại texture chữ đã huỷ). Hạ về 8.22 là trả lại hai lỗi
đó để đổi lấy một con số nằm trong nhiễu.

Ghi chú vận hành: `npm install pixi.js@x` đổi pin chính xác `"8.23.0"` thành dải `"^8.23.0"`.
Đã trả lại pin — để dải thì một lần `npm install` sau tự nhảy 8.24 và không ai biết bản vừa
đo là bản nào.

---

### Lượt 41 — 13/11/2026 · Mục 5 bước ĐO: 243 lô vẽ nằm ở đâu

Tổng số lô vẽ nói "đang tốn", không nói "tốn ở đâu". `tools/browsertest/drawbreak.mjs` tắt
mọi lớp trừ một, vẽ một khung, đọc bộ đếm — làm vậy cho từng lớp. Kèm theo là những thứ GÂY
ngắt lô, đếm bằng cách duyệt cây: số nguồn texture khác nhau, số blend mode, số vật không gom
lô được (Graphics/Text/Mesh), số filter và mask.

Cảnh thật, 3 người trong tầm, mình Đạo Tổ 1 050 kiếm:

| lớp | lô vẽ | nút | texture | blend | graphics | text | filter | mask |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| **entities** | **120** | 1 557 | **86** | 2 | **218** | 16 | 0 | 3 |
| **ground** | **100** | 1 266 | 54 | 1 | 2 | 0 | 1 | **48** |
| glow | 9 | 7 | 1 | 2 | 4 | 0 | 1 | 0 |
| gates | 5 | 6 | 0 | 1 | 5 | 0 | 0 | 0 |
| rings | 4 | 25 | 2 | 1 | 15 | 0 | 0 | 0 |
| decor | 2 | 63 | 3 | 1 | 0 | 0 | 1 | 0 |
| orbs · ambient · floattext | 1 mỗi lớp | | | | | | | |
| zone-under · canopy · skill-1 · skill-2 · vfx | 0 | | | | | | | |
| **tổng** | **243** | | | | | | | |

**Hai lớp chiếm 220 trên 243 lô. Mười hai lớp còn lại cộng lại 23.**

`ground` — **48 mask**. Mỗi mask là một lượt vẽ ra texture riêng, thứ đắt nhất bảng. Đây là
mặt nạ trộn nền chia theo ô 1 024 đơn vị (§8.6 mục 1, lượt #11). Chia ô đã cứu 1,4 GB bộ nhớ
GPU, nhưng cái giá là mỗi ô một mask.

`entities` — **86 nguồn texture khác nhau** và **218 Graphics** trong một lớp. Mỗi lần hai vật
liền nhau dùng nguồn texture khác nhau là một lần ngắt lô; Graphics thì không gom lô được với
sprite. 1 557 nút mà chỉ 120 lô nghĩa là phần sprite ĐANG gom tốt — chỗ vỡ là 86 nguồn và
218 Graphics.

Đáng chú ý: `rings` chỉ **4 lô** cho 1 050 thanh kiếm. Bước 1 (#39) làm xong việc của nó —
vòng kiếm không còn là chỗ đáng sửa, cả về thời gian lẫn về số lô.

Vòng tối ưu kế tiếp nhắm đúng hai lớp đó, không nhắm chỗ khác.

---

### Lượt 42 — 13/11/2026 · §13.10 mục 1: sổ VRAM theo hạng mục (hiện trạng)

**Cảnh ĐÔNG** (phòng có 6–11 người, mình Đạo Tổ 1 050 kiếm + hào quang Tiên giới, 1920×1080
tỉ lệ điểm ảnh 1, chất lượng Vừa) — `tools/browsertest/vram.mjs`:

| Hạng mục | MB đo được | Trần §13.10 | |
|---|---:|---:|---|
| Atlas nhân vật | **70,0** | 24 | vượt 2,9× |
| Nền | **69,2** | 4 | vượt **17×** |
| Vật cản · decal · vật phẩm | **49,3** | 6 | vượt 8,2× |
| Bộ đệm khung · bộ lọc | **68,9** | 12 | vượt 5,7× |
| VFX · hào quang · UI | **14,8** | 4 | vượt 3,7× |
| Chữ/số bay | 0,0 | 2 | đạt |
| chưa khai hạng mục | 8,8 | 0 | — |
| **TỔNG** | **280,9** | **50** | **vượt 5,6×** |

Ba lượt đo cho 280,9 · 290,5 · 301,3 MB — cảnh thật đổi theo bot như mọi lần, nên con số để
so trước/sau là **cảnh thử cố định: 63,3 MB**, trong đó riêng `Nền` đã 43,1 MB.

**Ba lần bộ phân loại nói dối, và vì sao** — ghi lại vì cả ba đều là cùng một bài học:

1. Lượt đầu: **231 trên 290 MB rơi vào "chưa khai hạng mục"**, nhãn đọc ra `fe/none`,
   `it/CANVAS`, `b/CANVAS`. Bản build thật **minify tên lớp**, nên mọi cách đoán theo
   `constructor.name` đều chết trong production và chỉ sống trên máy dev.
2. Cột "Atlas nhân vật" ra **0,00 MB** trong khi atlas nhân vật nằm chình ình ở dòng chưa
   phân loại: tôi gõ `/chars/` còn thư mục thật là `assets/characters/`.
3. 42 MB bộ đệm 1920×1080 cũng rơi vào "chưa phân loại" — nhận ra bằng cách khác: nguồn
   **không có tài nguyên phía CPU** (`…/none`) thì đó là bộ đệm chỉ sống trên GPU.

Nên sổ xếp loại theo ba tầng: **khai tường minh** (`declareTexture`, ghi luôn vào
`source.label` chứ không chỉ WeakMap — Pixi có đường dựng lại `TextureSource` và khi đó khoá
WeakMap không còn khớp) → **đường dẫn tệp thật** → **cỡ và loại tài nguyên**. Rơi hết thì vào
`KHÁC`, và `KHÁC` có **trần 0 MB** nên sổ đỏ ngay byte đầu tiên. Còn 8,8 MB (3%) chưa truy ra,
trong đó 8 MB là tám canvas 512² chưa tìm được chỗ tạo — để nguyên trong `KHÁC` cho nó kêu.

F3 có thêm một dòng, **chỉ hiện khi vượt**, nêu đích danh hạng mục.

**Đọc ra việc phải làm**, đúng thứ tự spec đã xếp: `Nền` 69 MB (bake RenderTexture của lượt
#39 chính là một phần — 1 MB mỗi ô × hơn ba chục ô) → thay bằng shader trộn; `Bộ đệm khung`
69 MB → bloom nửa độ phân giải + `antialias:false`; `Atlas nhân vật` 70 MB → KTX2 + trần 6
atlas; `Vật cản/decal` 49 MB → gom atlas KTX2.

---

### Lượt 43 — 13/11/2026 · §13.10 mục 2: nền bằng shader trộn

Đời thứ ba của lớp nền. Đời 1 (mặt nạ sprite): 100 lô vẽ, 48 mask. Đời 2 (nướng
RenderTexture, lượt #39): 5 lô vẽ nhưng **69 MB VRAM** — đổi một vấn đề lấy một vấn đề
khác. Đời 3: một mesh mỗi ô, một shader lấy mẫu 3 tile theo toạ độ thế giới và trộn theo
một mặt nạ 128² gói hai lớp vào kênh R/G.

| | Nền (MB) | Tổng VRAM | Lô vẽ ground |
|---|---:|---:|---:|
| đời 1 (mặt nạ) | ~5 | – | 100–124 |
| đời 2 (nướng) | **43,1** | 63,3 | **4** |
| đời 3 (shader) | **6,5** | **25,5** ✅ | 34 |

Cảnh đông: tổng VRAM **280,9 → 225,3 MB**. Cảnh thử **lần đầu nằm dưới trần 50 MB**.

Lô vẽ ground 4 → 34 (một mesh mỗi ô) là bước lùi có ý thức: ngân sách VRAM là thứ spec
v6.55 đặt lên trước, và 30 lô vẽ là giá rẻ hơn 36 MB. Gom về 1 lô (một geometry cho cả lưới
ô + atlas mặt nạ) để dành cho lượt sau nếu trần 120 lô bị đe doạ.

**Bốn lần `scenediff` báo đỏ, và mỗi lần nó chỉ ra một thứ khác nhau** — đây là lần đầu bài
so ảnh thật sự dẫn đường chứ không chỉ gác cổng:

| lệch | nguyên nhân |
|---:|---|
| 21,2/255 · 47% | gieo một hạt giống chung rồi lệch pha, thay vì ĐÚNG hạt `<map>:<cx>:<cy>:<lớp>` của bản cũ |
| 9,17/255 · 17% | *(giả thuyết alpha của tile — sai, tile vốn đục)* |
| 9,31/255 · 17,6% | bước làm nhoè: bản cũ `drawImage` bản blur **chồng lên** bản gốc qua nền trong suốt nên mép chỉ MỀM đi; bản tôi alpha 255 khắp nơi nên blur THAY SẠCH |
| **1,48/255 · 0,64%** | tile 512 px phủ **400** đơn vị, nên `tilePosition = -x·tileScale` của bản cũ cho ra `uv = local/400 + x/512` — lệch một nhịp ở mỗi mép ô. Đó là NẾP CŨ, phải giữ |
| **1,13/255 · 0,60%** | lớp NỀN thì ngược lại: nó vốn phủ cả bản đồ nên phải căn theo thế giới. Hai lớp dùng hai gốc lát khác nhau |

Phần dư 1,13/255 (trung bình **chưa tới nửa phần trăm một mức xám**) là sai khác lấy mẫu
mặt nạ: bản cũ kéo giãn một sprite 128² qua đường lọc của Pixi, bản mới lấy mẫu thẳng trong
shader. Mắt không thấy; bảng lệch theo ô cho thấy nó rải đều 0–3/255, không dồn vào đâu.

Ngưỡng `scenediff` mặc định (0,3/255) đặt cho những thay đổi PHẢI giống từng byte. Lượt này
viết lại cách hợp ảnh của cả lớp nền, nên nó không thể giống từng byte — ảnh mốc được chụp
lại sau bước này, và các bước sau so với mốc mới.

---

### Lượt 44 — 13/11/2026 · §13.10 mục 6: bộ lọc

Sổ VRAM liệt kê được từng đích vẽ đang sống, và nó nói thẳng vấn đề: **bốn bản của MỖI cỡ**.

```
42,19 MB  4× 1920x1080     40,00 MB  4× 1920x1024
21,33 MB  4× 1024x1024      5,33 MB  4× 512x512
```

Đó là `TexturePool` của Pixi giữ lại đích vẽ để dùng lại — hợp lý khi filter chạy liên tục,
nhưng bloom gắn **thường trực** trên lớp phát sáng, kể cả những khung KHÔNG có gì phát sáng,
và phần lớn thời gian chơi là như vậy.

Hai việc:
- **Tháo bloom khi lớp VFX rỗng**, gắn lại khi có gì sáng; chờ 30 khung rồi mới tháo (hiệu
  ứng hay có một hai khung trống xen giữa, gắn/tháo mỗi khung thì Pixi dựng lại đường ống).
  Tháo xong gọi `TexturePool.clear()` — không gọi thì Pixi giữ cả bốn bản mỗi cỡ cho tới khi
  có ai cần đúng cỡ ấy, tức là giữ mãi.
- **Bloom ở nửa độ phân giải**. Bloom chỉ lấy trung bình vùng lân cận; nửa độ phân giải gần
  như không thấy mà đích vẽ còn một phần tư byte.

| | Bộ đệm khung · bộ lọc | Tổng (cảnh đông) |
|---|---:|---:|
| trước | 79,5 MB | 213,6 MB |
| sau | **30,4 MB** | **185,2 MB** |

Hình: **0,003/255 · 59 pixel** — dưới cả nhiễu tự lặp của bài so ảnh.

Còn lại 30,4 so với trần 12: 10,6 MB là bộ đệm khung chính (1920×1080, không bỏ được),
10,6 MB là bốn đích 960×540 của bloom nửa độ phân giải, 9,3 MB là pool 512²/512×256/256².
Bước kế: bỏ `ColorMatrixFilter` trên `ground`/`decor` — đưa phép chỉnh màu vào thẳng shader
nền (chính xác tuyệt đối, miễn phí) và xử lý decal/decor riêng.

---

### Lượt 45 — 13/11/2026 · §13.10 mục 1: bỏ ColorMatrixFilter trên lớp nền

Phép chỉnh màu nền (ART_PROMPTS §9.0: dịu, tương phản thấp) chỉ đổi màu **từng điểm ảnh** —
không cần biết điểm bên cạnh. Một phép như vậy không đáng một container có filter, tức là
một đích vẽ toàn màn hình mỗi khung. Nay nó nằm trong chính shader trộn nền.

Ma trận lấy từ **chính `ColorMatrixFilter`** (dựng một cái, đọc `.matrix`, truyền vào
shader) chứ không nhân ba phép `saturate`/`brightness`/`contrast` bằng tay: nhân tay là một
cơ hội sai số mà `scenediff` bắt được nhưng không nói được sai ở đâu, và nếu ai đó đổi tham
số ở `backgroundFilter()` thì bản chép tay sẽ im lặng trôi khỏi bản thật.

Hai thứ phải dọn kèm, nếu không bỏ filter là hỏng hình:
- **`TilingSprite` phủ cả bản đồ bị bỏ hẳn.** Ô shader vốn đã phủ kín khung nhìn cộng một
  vành ô, nên nó là một lớp vẽ thừa — và quan trọng hơn, nó KHÔNG đi qua phép chỉnh màu
  trong shader, nên giữ lại là mép bản đồ hiện ra một mảng sáng hơn phần còn lại.
- **Decal chuyển từ `ground` sang `decor`.** Decal là sprite art thật, chưa chỉnh màu bằng
  shader được, nên nó phải ở lại dưới cái filter còn lại. `decor` vẽ ngay trên `ground` nên
  thứ tự nhìn thấy không đổi.

| | Bộ đệm khung · bộ lọc | Tổng VRAM (cảnh đông) |
|---|---:|---:|
| trước | 30,4 MB | 185,2 MB |
| sau | **27,8 MB** | **180,8 MB** |

Hình: **0,075/255 · 22 trên 921 600 pixel** — ĐẠT.

**Cái giá: lô vẽ.** Ô nền là một mesh một lô, và ở cảnh đông (camera Đạo Tổ lùi xa nhất) có
**72 ô trong tầm** → `ground` đi từ 5 lên 74 lô vẽ, tổng cảnh 424.

Đo giá thật của 31 lô vẽ thêm trên cảnh thử (`scenebench`, máy rảnh 0,51/nhân):

| CPU | Pixi vẽ ms | FPS | lô vẽ |
|---|---:|---:|---:|
| 1× | 1,66 | 60 | 54 |
| 4× | 3,50 | 60 | 54 |
| 6× | 4,84 | 60 | 54 |

So mốc #40 cùng cảnh (23 lô): 1,70 / 3,19 / 4,58 ms. Tức **+0,3 ms ở CPU 4×, FPS vẫn 60**.
Rẻ trên máy bàn, nhưng 424 lô ở cảnh đông vẫn vượt xa trần 120 của lượt trước.

**Cách chữa đã rõ, để lượt sau**: một geometry duy nhất cho cả lưới ô (mỗi ô một quad, thuộc
tính đỉnh trỏ vào ô mặt nạ) + **atlas mặt nạ** 1024² chứa 64 ô 128². Khi đó cả lớp nền là
**1 lô vẽ** và bộ nhớ mặt nạ cố định 4 MB thay vì tăng theo số ô.

---

### Lượt 46 — 13/11/2026 · Lớp nền: một geometry, một atlas mặt nạ

Lượt #45 để lại một món nợ: mỗi ô nền là một mesh, và cảnh đông có 72 ô → lớp nền ngốn 74
lô vẽ. Lý do mỗi ô phải là một mesh là **mặt nạ của nó là một uniform riêng**. Đưa mặt nạ
vào một ATLAS và chỉ số ô vào một **thuộc tính đỉnh** thì cả lưới gom được vào một lô.

| | lô vẽ ground | tổng cảnh đông | `Nền` | tổng VRAM |
|---|---:|---:|---:|---:|
| #45 (mỗi ô một mesh) | 74 | 424 | 8,25 MB | 180,8 MB |
| #46 (một geometry) | **3** | **162** | **8,00 MB** | **140,6 MB** |

Và `Nền` nay **cố định**: atlas 1024² (4 MB) + 3 tile, không tăng theo số ô dù người chơi đi
bao xa. Trước đây mỗi ô một mặt nạ 64 KB, nên con số bò theo quãng đường.

Cảnh thử (`scenebench`, máy rảnh 0,46/nhân): **26 lô vẽ**, Pixi vẽ **1,42 / 2,88 / 4,14 ms**
ở CPU 1×/4×/6× — nhanh hơn cả mốc #40 trước khi có shader nền (1,70 / 3,19 / 4,58 với 23 lô).

Hình: **0,100/255**, bản đồ lệch 16×9 gần như toàn số 0; phần `> 16` là các điểm ảnh lẻ ở
mép lưỡi kiếm (cảnh có 1 050 lưỡi mảnh, lệch dưới một điểm ảnh là đủ lật một mép tương phản).

**Hai cái bẫy đã sập trong lượt này**, cả hai đều thuộc loại "sai mà không ném lỗi":

1. **Thiếu chỗ trong atlas là vẽ SAI, không phải chậm.** Cảnh đông cần 72 ô, atlas 1024² chỉ
   có 64 ô 128². Khi hết chỗ, `slotFor` đuổi chính những ô vừa cấp trong cùng một lượt, và
   geometry trỏ vào mặt nạ của ô KHÁC — mặt đất hiện ra hoa văn sai mà không có lỗi nào được
   ném. Chữa bằng cách gói **hai ô nền vào một ô atlas** (ô chẵn ở kênh R,G — ô lẻ ở B,A),
   sức chứa 128 ô trong đúng 4 MB.
2. **Canvas 2D không dùng làm atlas dữ liệu được.** Canvas lưu màu ĐÃ NHÂN ALPHA, nên
   `getImageData` ở chỗ alpha = 0 trả về RGB = 0: ghi ô chẵn vào R,G rồi quay lại ghi ô lẻ
   vào B,A sẽ **xoá sạch ô chẵn**. Ở đây alpha là dữ liệu chứ không phải độ trong suốt, nên
   atlas phải là một `Uint8Array` qua `BufferImageSource` với `alphaMode: no-premultiply`.

Nửa texel cũng đáng một dòng: lùi nửa texel vào trong ô atlas (để lấy mẫu tuyến tính không
hút sang ô bên) làm `scenediff` **0,47/255**; dùng trọn ô thì còn **0,10/255**. Mặt nạ là một
trường mờ nhoè nên phần hút sang ô bên nhỏ hơn hẳn sai số do co mặt nạ lại 127/128.

---

### Lượt 47 — 13/11/2026 · Bỏ hẳn ColorMatrixFilter

Phép chỉnh màu nền (ART_PROMPTS §9.0) nay nằm ở hai chỗ, **cùng một ma trận**:
- **lớp nền** — tính trong shader trộn (#45);
- **decal và trang trí** — áp vào CHÍNH ẢNH lúc build, trong `tools/asset-pipeline`.

`assets/src` không đổi một byte (luật 13); chỉ `assets/dist` từ nay là ảnh đã chỉnh màu.

| | Bộ đệm khung · bộ lọc | Tổng (cảnh thử) |
|---|---:|---:|
| trước | 27,8 MB | 25,45 MB |
| sau | **0,00 MB** | **23,59 MB** |

Hình: **0,030/255 · 63 trên 921 600 pixel** — đạt cả hai ngưỡng. Gói chặn vào trận
**4,47 MB** (ngân sách §13.7 là 8 MB), toàn bộ game 8,58 MB.

**Một nguồn sự thật, và một bài canh.** Ma trận phải giống nhau ở cả hai chỗ, nhưng
asset-pipeline chạy trong Node và không có PixiJS. Nên phép toán nằm ở `tools/colorgrade.mjs`
(JS thuần, chép từ `ColorMatrixFilter`), và `client/scripts/colorgrade-check.ts` so nó với
Pixi **trong mỗi lần build**.

Bài canh đó bắt lỗi ngay lần chạy đầu: tôi nhân ma trận ngược thứ tự
(`multiply(mới, cũ)` thay vì `multiply(cũ, mới)` như `_loadMatrix` của Pixi), và offset ra
**0,10 thay vì 0,09** — thiếu đúng một lần nhân với brightness 0,9. Phép nhân ma trận không
giao hoán, và chỗ sai này nếu lọt thì chỉ hiện ra thành "màu hơi lệch" giữa mặt đất và mấy
cụm cỏ trên nó — thứ không ai gọi tên được và sẽ sống rất lâu.

Bài canh cũng là lưới an toàn cho ngày PixiJS đổi công thức `saturate`/`contrast`: build đỏ
ngay, thay vì màu nền âm thầm trôi sau một lần nâng cấp. (Chạy Pixi trong Node cần một
`document` giả — nó dựng canvas ngay lúc nạp module để dò độ chính xác shader.)

Còn lại trên cảnh thử: `Nền` 9,33 MB (atlas mặt nạ 4 MB + 3 tile chưa nén) và 4 MB chưa khai
hạng mục. Cả hai là việc của bước KTX2.

---

### Lượt 48 — 13/11/2026 · §13.10 mục 3: KTX2

| | cảnh thử | atlas nhân vật | vật cản/decal |
|---|---:|---:|---:|
| WebP | 23,59 MB | 6,75 | 2,33 |
| KTX2 | **15,53 MB** | **1,69** | **1,33** |

Tải về: `home` 0,90 → **1,07 MB** · `boot` 2,69 → **3,13 MB** · toàn bộ 8,51 → **11,69 MB**
(ngân sách chặn vào trận 8 MB vẫn đạt). Ảnh lệch 2,30/255 — đó là giá của nén khối, không
phải lỗi.

**Bốn lần phải sửa, và mỗi lần là một kiểu "thành công giả":**

1. **Bước dọn tệp mồ côi xoá sạch `.ktx2` vừa ghi.** Danh sách giữ chỉ lấy `entry.url`, mà
   KTX2 nằm ở `entry.ktx.url`. Pipeline báo ghi xong, log đủ số byte, `find` trả về 0. Mọi
   bước TRƯỚC bước dọn đều báo thành công.
2. **Bộ đệm pipeline không biết chính pipeline đã đổi.** Fingerprint là `sha(kế hoạch + byte
   nguồn)` — nó bắt "art đổi" và "kế hoạch đổi", không bắt "cách dựng đổi". Nên lượt #47
   (chỉnh màu decal) **chưa bao giờ được áp**: tôi chạy build, thấy ĐẠT, commit — trong khi
   mọi tệp decal vẫn là bản dựng từ 30/10. Nay có `PIPELINE_VERSION` nằm trong fingerprint.
3. **Manifest rơi mất trường `ktx`.** 296 tệp có trên đĩa, 0 tệp trong manifest, client vẫn
   tải WebP. Bảng VRAM không đổi một con số nào — và nếu không hỏi "sao không đổi gì" thì
   đây là một lượt tối ưu "xong" mà chẳng làm gì.
4. **Bộ đọc KTX2 không tự đăng ký.** `import 'pixi.js'` không kéo theo nó; phải
   `import 'pixi.js/ktx2'`. Thiếu nó thì mọi tệp tải về xong rồi bị bỏ với đúng một dòng
   cảnh báo trong console — nhân vật về placeholder, mặt đất thành mảng xanh trơn, **và bảng
   VRAM báo 6,93 MB, đẹp hơn bao giờ hết**. Một cái sổ chỉ đếm thứ nạp được sẽ luôn khen
   một lượt tối ưu làm hỏng hết art.

Sổ VRAM cũng phải sửa theo: texture nén đi qua `compressedTexSubImage2D` (WebGL2 cấp phát
bằng `texStorage2D` rồi nạp từng mức), và cỡ thật là **số byte đã truyền**, không phải
`w·h·4` — tính theo RGBA là báo gấp 4–8 lần cho đúng thứ vừa được nén.

**Hai chỗ phải lùi khỏi spec, vì dung lượng TẢI VỀ:**
- Ngưỡng cỡ **512 px**, không phải 256: nhóm `home` đi từ 0,90 lên **4,24 MB** khi nén cả
  ảnh chân dung 256². UASTC tốn ~1 byte/điểm ảnh bất kể ảnh đơn giản đến đâu.
- **`ui` dùng ETC1S** dù spec xếp nó cùng nhóm VFX (UASTC): `ui/home_bg.png` đi từ 244 KB
  lên **2 456 KB**. ETC1S giữ nguyên cái lợi VRAM mà tải về còn nhẹ hơn WebP.

---

### Lượt 49 — 13/11/2026 · §13.10 mục 4: trần 6 atlas nhân vật

Cơ chế nhả sau 10 giây đã có từ Q30. Thiếu là **trần cứng**: 10 giây là để tránh nạp lại
liên tục khi một người đi ra đi vào khung nhìn, nhưng trong phòng 20 người với 10 loại nhân
vật thì ai cũng "vừa mới rảnh" nên không ai bị nhả, và cả mười atlas nằm đó cùng lúc.

Trần là lưới an toàn, không thay cơ chế kia: chỉ ra tay khi đã quá số, luôn nhả con rảnh lâu
nhất trước, và **không bao giờ đụng** nhân vật đang hiện hay nhân vật của chính mình — nhả
chúng là người chơi thấy placeholder, đúng thứ §13.7 cấm.

`Atlas nhân vật` cảnh đông: **16,44 → 14,56 MB** (trần hạng mục 24 — đạt). Hình: 0,003/255.

**Phần CHƯA làm của mục 4**: atlas 1024 cho điện thoại / chất lượng Thấp. Nó cần pipeline
xuất thêm một biến thể cỡ và manifest mang hai bản — một lượt riêng.

### Hiện trạng sau mục 4 — còn vượt

| Hạng mục | cảnh đông | trần | |
|---|---:|---:|---|
| Vật cản · decal · vật phẩm | **28,1** | 6 | 87 texture |
| VFX · hào quang · UI | **13,9** | 4 | 49 texture |
| Atlas nhân vật | 14,6 | 24 | đạt |
| chưa khai hạng mục | 8,5 | 0 | |
| Nền | 6,0 | 4 | |
| **TỔNG** | **71,0** | **50** | |

---

### Lượt 50 — 13/11/2026 · Cổng kiểm 4 điều, và ba chỗ ngốn VRAM không nằm ở art

**Cổng kiểm** (`tools/browsertest/vramgate.mjs`) — bốn điều, phải đạt cả bốn:
0 placeholder · đúng định dạng nén · hình không đổi so ảnh mốc trong repo · VRAM trong ngân
sách. Lý do phải có bốn nằm ở lượt #48: bật KTX2 mà quên `import 'pixi.js/ktx2'` làm art
hỏng hết, **và bảng VRAM báo 6,93 MB — con số đẹp nhất từ trước tới giờ**. Một cổng chỉ nhìn
VRAM sẽ cho qua, và còn khen, một lượt tối ưu vừa xoá sạch art.

**Kế hoạch "gom atlas để giảm VRAM" dựa trên một giả định SAI.** Gom atlas giảm LÔ VẼ chứ
không giảm số điểm ảnh, mà số điểm ảnh mới là thứ chiếm VRAM. Đo ra thủ phạm thật của hạng
mục "vật cản · decal · vật phẩm" (28,8 MB / trần 6):

| | |
|---|---|
| 20,67 MB | **62 texture 256² do MÃ GAME dựng** (`kx:world`) |
| 0,08 MB | một decal art thật (`decals/pebbles.ktx2`) — đã nén đúng |

Tức là **không phải tệp art**, mà là `skirtTex` trong `decals.ts`: một canvas RGBA 256² cho
MỖI (loại vật cản, biến thể) — khoảng 16 × 4 trong một khu. Thứ nó vẽ ra là một vệt bóng
mềm cộng mấy chấm vụn, phóng to bằng chân vật cản; không có chi tiết tần số cao để mất. Hạ
còn 128²: **20,7 → 3,8 MB**.

Hai chỗ cùng họ:
- **Nền minimap 512²** (4 tấm, 5,3 MB) — bản đồ nhỏ hiện ở góc màn hình cỡ 150–200 px. Hạ 256².
- **Chuỗi đích vẽ của bloom** 4 bản mỗi cỡ (960×540, 960×512, 512², 256²) = **27 MB**, nhiều
  hơn cả atlas nhân vật. Bloom chỉ lấy trung bình vùng lân cận rồi cộng sáng, nên hạ từ nửa
  xuống **một phần tư** độ phân giải: **17,2 → 4,97 MB**, đạt trần 12.

Và một chỗ ở art: **ngưỡng cỡ phải TÁCH theo chế độ nén**. UASTC tốn ~1 byte/điểm ảnh bất kể
ảnh đơn giản đến đâu nên chỉ dùng từ 512 px; ETC1S thì NHẸ HƠN WebP nên hạ xuống 128 px là
lợi cả VRAM lẫn tải về. Để chung một ngưỡng 512 thì 71 decal 256² nằm nguyên ở WebP.

| | trước lượt này | sau |
|---|---:|---:|
| Vật cản · decal · vật phẩm | 28,8 | **16,1** |
| Bộ đệm khung · bộ lọc | 17,2 | **4,97** ✅ |
| **TỔNG cảnh đông** | **95,5** | **67,4** |

Hình: 0,13/255 (bloom 1/4 độ phân giải làm mềm viền hào quang).

---

### Lượt 51 — 13/11/2026 · Lọt trần 50 MB, và 8 MB "bộ đệm khung" hoá ra là canvas CHỮ

Ba đòn bẩy cuối của mục 1(a), đo trên cảnh ĐÔNG 1920×1080 @ tỉ lệ điểm ảnh 1, chất lượng
`medium` (máy ở load 4,72 / 12 nhân = 0,39 — trong luật 16):

| Hạng mục | #50 | ảnh nhỏ luôn ETC1S | vật cản 384 + mặt nạ 64² | trần |
|---|---:|---:|---:|---:|
| Atlas nhân vật | 14,6 | 14,78 | 14,85 | 24 ✅ |
| Nền | 6,0 | 7,33 | **3,00** | 4 ✅ |
| Vật cản · decal · vật phẩm | 16,1 | 15,56 | **11,71** | 6 ❌ |
| VFX · hào quang · UI | 13,9 | **3,85** | 3,68 | 4 ✅ |
| Chữ/số bay | 0 | 0 | 0 | 2 ✅ |
| Bộ đệm khung · bộ lọc | 4,97 | 4,30 | 4,30 | 12 ✅ |
| chưa khai hạng mục | 8,5 | 8,58 | 8,78 | 0 ❌ |
| **TỔNG** | **67,4** | 51,16 | **46,32** | **50 ✅** |

Ba thay đổi:

1. **Dưới 512 px thì LUÔN ETC1S**, kể cả thư mục thuộc nhóm UASTC (`PIPELINE_VERSION` 6).
   40 texture kiếm/VFX 256² đang kẹt ở WebP vì ngưỡng UASTC là 512. VFX **15,66 → 3,85 MB**.
2. **Vật cản `maxPx` 512 → 384** (`PIPELINE_VERSION` 7). 24–31 tấm viền trong tầm, mỗi tấm
   bớt 44% điểm ảnh: **4,50 MB thay vì 8,00**. Đây cũng chính là cách cắt tải về mà B8 đề ra.
3. **Mặt nạ trộn nền 128² → 64² mỗi ô** → atlas mặt nạ 1024² (4 MB) còn 512² (1 MB).
   Tần số sóng nhân đôi để bù: nhiễu sinh theo toạ độ texel, hạ nửa độ phân giải mà giữ
   nguyên tần số là mảng loang to gấp đôi trong toạ độ THẾ GIỚI, tức đổi mặt cả bản đồ.

Hình: 1,822/255 · 1,188% pixel so ảnh mốc. **Trên ngưỡng, và vẫn nhận.** Bản đồ lệch 16×9
cho thấy chênh rải ĐỀU trên nền (2–5/255 mỗi ô), không dồn vào vật cản hay nhân vật — thủ
phạm là mặt nạ nền lấy mẫu lại, không phải ảnh nén hỏng. Đã soi mắt thường. Ảnh mốc chụp
lại, bản cũ giữ ở `docs/review/13-buoc1-vongkiem/testbed-ref-truoc-nen64.png`, lý do ghi
trong README cùng thư mục.

#### 8 MB "chưa khai hạng mục" là canvas CHỮ, không phải bộ đệm khung

Suốt bốn lượt tối ưu, 8 canvas 512² nằm lì trong hạng mục KHÁC với cái nhãn `b/CANVAS` —
tên lớp đã minify, không chỉ được chỗ tạo. `trackTextureFrom` không bắt được vì chúng không
đi qua `Texture.from`.

Cách bắt: móc ngăn xếp vào **`document.createElement`** và ghi thẳng lên thẻ `<canvas>` lúc
nó ra đời (sau `?textrace=1`). Canvas nào cũng phải qua đó, nên không đường nào lọt. Kết quả:

```
8,00 MB  6× 512x512  CanvasPool-CDvr-ucy.js:4:34956 ← CanvasPool-CDvr-ucy.js:23:
0,40 MB  19× 64x64   CanvasPool…
0,21 MB  20× 32x64   CanvasPool…
```

`CanvasPool` là bể canvas Pixi cấp cho **`Text`**. Pixi làm tròn cỡ canvas chữ lên luỹ thừa
2, nên một dòng tên cỡ 300×40 ăn trọn một tấm 512×512 = 1 MB. Sáu tấm = 6,71 MB, trong khi
trần của hạng mục "Chữ/số bay" là **2 MB**.

Sổ đã xếp lại cho đúng: `CanvasPool` và mọi texture nền canvas chưa khai → hạng mục **chữ**,
không còn chui vào "bộ đệm khung". Bảng sau khi xếp lại (lượt đo 3 người trong tầm, TỔNG
28,35 MB): chữ **6,71 / 2 ❌**, bộ đệm khung 2,00 / 12 ✅, KHÁC **0,00** ✅.

Đây là đòn bẩy VRAM lớn nhất còn lại và là đúng mục 5 của §13.10 (gom chữ vào một atlas động
trần 2 MB). Chưa làm trong lượt này: mục tiêu ≤ 50 MB đã đạt, và việc kế tiếp theo thứ tự
chủ dự án chốt là giảm lô vẽ.

#### Cổng kiểm chuyển sang chặn cả bốn điều

`tools/deploy.sh` bỏ `--warn-vram`: cảnh đông 46,3/50 nên điều 4 (VRAM) chặn như ba điều kia.


### Lượt 52 — 13/11/2026 · KTX2 đang ĐÁNH ĐỔI VRAM LẤY LÔ VẼ (B30)

Cảnh thử ĐÔNG mới (`?scene=testbed&crowd=1`: 12 người + 64 vật cản đủ 10 loại, xếp lưới cố
định — cảnh thật cho 185 rồi 447 lô vẽ trên cùng một build nên không so được):

| | lô vẽ `entities` | lô vẽ cả cảnh | nguồn ảnh của `entities` |
|---|---:|---:|---:|
| trước | 128 | 184 | 26 |
| gom atlas vật cản | 128 | 184 | **17** |
| + gom vệt bóng vào 1 atlas | 128 | 184 | **2** |
| + KTX2 nhân sẵn alpha | **17** | **61** | 2 |

Cảnh THẬT: **704 → 150** lô vẽ.

#### Chuyện gì đã xảy ra

Bắt đầu từ một con số: lớp `entities` tốn **đúng 2 lô vẽ cho MỖI vật cản**. Giả thuyết đầu
là "quá nhiều texture" — 97 nguồn ảnh trong một lớp, mỗi loại vật cản × mỗi hướng một tệp
384² riêng. Nên gom: 32 tệp vật cản → 6 trang 2048² (gom THEO NHÓM TẢI, không gom tất, vì
`boot` tải trước khi vào trận còn `zone_*` chỉ tải khi vào khu đó).

Gom xong: **26 → 17 → 2 nguồn ảnh, và lô vẽ KHÔNG nhúc nhích.** Giả thuyết sai.

Phép thử quyết định: ép MỌI sprite trong lớp dùng chung một texture → 184 tụt xuống 72. Vậy
vẫn là chuyện texture, nhưng không phải số lượng. Đọc chế độ alpha của hai nguồn:

```
kx:world (vệt bóng, canvas)      → premultiply-alpha-on-upload
_pack_0_boot.ktx2 (vật cản, nén) → no-premultiply-alpha
```

Hai chế độ cần hai PHÉP TRỘN khác nhau. Đổi phép trộn giữa chừng là cắt lô vẽ — kể cả khi
còn thừa chỗ texture (máy đo có 32 đơn vị). Vật cản và vệt bóng nằm xen kẽ nhau theo thứ tự
y, nên mỗi cặp là một lần đổi.

Tức là **lượt bật KTX2 (#48) vừa hạ VRAM ba lần vừa nhân lô vẽ lên gấp bốn**, và không ai
thấy vì hai thứ đó đo bằng hai bài khác nhau. Sửa: pipeline nhân alpha vào điểm ảnh trước
khi nén, client khai `premultiplied-alpha`. Hai bên phải đi cùng nhau — lệch một bên là viền
mọi ảnh nén tối đi (nhân hai lần) hoặc sáng lên (không nhân lần nào).

#### Hai "thành công giả" trong cùng một lượt

1. `sharp.premultiply()` **không tồn tại** ở bản sharp trong repo. `buildKtx` nuốt lỗi từng
   tệp, nên **401 tệp KTX2 biến mất trong im lặng** — và bài đo lô vẽ cho đúng con số đẹp
   mong đợi (184 → 61), vì cả cảnh rơi về WebP. Nếu lúc đó tôi chỉ nhìn lô vẽ thì đã commit.
   Bắt được vì bảng VRAM ngay sau đó nhảy lên 90,63 MB. Nay pipeline **dừng hẳn** khi quá 5
   tệp không nén được, và in `KTX2: <n> tệp nén khối` mỗi lượt build.
2. Sửa đúng hàm rồi build lại: VRAM **vẫn** 90 MB. Bộ đệm pipeline còn giữ 401 mục
   `version 8` KHÔNG có KTX2 do lượt hỏng ghi vào, và `PIPELINE_VERSION` không bắt được
   "lượt trước chạy hỏng". Nay bộ đệm tự chữa: mục nào nói "không có bản nén" trong khi
   `ktxFor` nói "phải có" thì coi như hỏng, dựng lại.

#### Số cuối, cổng kiểm đạt cả bốn

```
cảnh ĐÔNG · 11 người · medium · 1920×1080 @ 1
  12,12 / 24  Atlas nhân vật          3,33 / 4   Nền
  12,43 /  6  Vật cản · decal ← VƯỢT  3,99 / 4   VFX · hào quang · UI
   8,78 /  2  Chữ/số bay ← VƯỢT       4,30 / 12  Bộ đệm khung
  44,95 / 50  TỔNG — đạt
0 placeholder · ktx2 325 tệp / webp 12 · hình cảnh thử không đổi
```

Tải về không đổi: toàn bộ game 8,28 MB, chặn vào trận 4,19 / 8 MB.


### Lượt 53 — 14/11/2026 · Chữ 8,78 → 1,70 MB, và điện thoại lần đầu lọt trần 32 MB

| Hạng mục | 13/11 | nay (máy tính) | nay (điện thoại) | trần PC / ĐT |
|---|---:|---:|---:|---|
| Atlas nhân vật | 12,12 | 13,06 | **7,74** | 24 / 6 |
| Nền | 3,33 | 2,67 | 2,00 | 4 / 2 |
| Vật cản · decal · vật phẩm | 12,43 | **9,51** | 8,97 | 6 / 3 |
| VFX · hào quang · UI | 3,99 | 3,74 | 3,62 | 4 / 2 |
| Chữ/số bay | 8,78 | **1,66** | 2,52 | 2 / 2 |
| Bộ đệm khung · bộ lọc | 4,30 | 4,30 | 0,00 | 12 / 8 |
| **TỔNG** | **44,95** | **29,6–34,9** | **25,9–29,8** | **50 / 32** |

(Khoảng là vì cảnh thật đổi theo số người trong tầm; cổng kiểm đo lại mỗi lượt deploy.)

#### Chữ: ba thủ phạm, không cái nào đoán được từ mã nguồn

Hạng mục "Chữ/số bay" vượt trần hơn bốn lần, và `CanvasPool` của Pixi chỉ để lại cái nhãn
"canvas 512×512". Phải khai hạng mục cho từng trang atlas font mới thấy:

1. **Ba `BitmapFont` riêng** (tên 36/800, cảnh giới 26/700, tiêu đề 26/700 nghiêng). Mỗi font
   một atlas; bộ ký tự tiếng Việt ~230 glyph cần **hai trang 512² mỗi font** = 8,5 MB. Gộp
   về một font, chữ nghiêng làm bằng `skew.x` — một phép biến hình, 0 điểm ảnh thêm.
2. **Pixi sinh glyph ở `resolution` 2** → diện tích gấp bốn. Chữ trong game nằm trong THẾ
   GIỚI rồi còn bị camera thu nhỏ: một cái tên cỡ 36 chỉ cao 16–20 điểm ảnh trên màn hình.
   Raster 2× là vẽ chi tiết cho thứ không ai thấy.
3. **`padding` mặc định 4 điểm ảnh quanh MỖI glyph** làm bộ ký tự tràn sang trang thứ hai
   một cách sít sao — trang thứ hai tốn nguyên 1 MB cho vài chục glyph cuối. Hạ xuống 2 thì
   vừa đúng một trang.

Cộng thêm: nhãn số kiếm của Bó Kiếm dùng `Text`, mỗi cái xin `CanvasPool` một canvas riêng
làm tròn lên luỹ thừa 2 → **29 texture 64² rời, 0,60 MB**. Đổi sang `BitmapText` dùng chung
atlas; viền đen giả bằng một bản đen to hơn 12% nằm sau.

Hình: 0,155/255 (ngưỡng 0,3 — đạt). Bản đồ lệch cho thấy chênh lệch **chỉ ở bốn ô bảng tên**,
mọi ô khác bằng 0; đã cắt vùng bảng tên phóng 2× soi tận mắt, nét chữ và độ đậm y như cũ.

#### Điện thoại: đo thật, không chia nhẩm

Atlas nhân vật có thêm bản 1024 cho điện thoại / chất lượng Thấp. Sprite co theo CHIỀU CAO
THẾ GIỚI (`k = h / texture.height`) nên bản nhỏ **không đổi bố cục**, chỉ đổi độ nét — và
trên màn 6 inch một nhân vật cao khoảng 90 điểm ảnh. Atlas nhân vật trên điện thoại
**13,1 → 7,7 MB**.

Trang gom vật cản trước để cứng rộng 2048, nên một nhóm 2 ảnh 384² vẫn chiếm trang 2048×384
— 75% là khoảng trống trong suốt, mà trên GPU khoảng trống tốn đúng bằng ảnh. Cắt sát:
vật cản **12,4 → 9,5 MB**.

Cổng kiểm nay đo **hai lượt**: máy tính 1920×1080 @1 (trần 50) và điện thoại 390×844 @3
(trần 32). `isMobile()` quyết định cả cột trần LẪN việc lấy atlas bản nhỏ, nên đo bằng cửa
sổ máy tính rồi chia nhẩm là đoán. Giới hạn nói rõ: Chromium giả lập iPhone vẫn chạy trên
GPU máy bàn (BC7/BC1 thay vì ASTC/ETC2). Số byte mỗi điểm ảnh bằng nhau nên con số dùng
được, nhưng nó **không thay được** một lượt chơi thật trên máy thật — B13b vẫn mở.

---

### Lượt 54 — 14/11/2026 · Rà "bài đo đứng yên một chỗ"

Sau vụ 13/11 (một lỗi vẽ làm ba người chơi văng khỏi trận trong khi mọi cổng đều xanh, vì
không bài nào ĐỔI KHU), rà lại toàn bộ bài đo theo việc người chơi làm hằng ngày:

| việc | trước 14/11 | nay |
|---|---|---|
| đổi khu | không bài nào | `drawguard.mjs` — 5 khu, 0 lỗi vẽ |
| máy không hỗ trợ nén khối | không bài nào | `nocompress.mjs` |
| dùng kỹ năng nhiều lượt | chỉ `skillshots` (chụp ảnh) | `daily.mjs` |
| đổi mức chất lượng | chỉ `qualitycost` (đo ms) | `daily.mjs` |
| đổi cỡ cửa sổ | chỉ `filtercrash` | `daily.mjs` |
| chuyển tab đi/về | **không bài nào** | `daily.mjs` |
| mạng rớt rồi có lại | **không bài nào** | `daily.mjs` |
| chết rồi "Chơi tiếp" | **không bài nào** | `daily.mjs` |
| F5 giữa trận | `rejoin.mjs` (luật §7.1) | + `daily.mjs` (lỗi vẽ) |

`daily.mjs` đi hết 15 bước trong MỘT phiên và sau mỗi bước hỏi ba câu: có lỗi vẽ thật không,
có ai đang vẽ bằng hình tạm không, còn ở trong trận không.

Nó mở đầu bằng **đối chứng âm chạy mỗi lượt**: ném một lỗi vẽ thật vào vòng vẽ và đòi thấy
nó. Một bài kiểm chưa bao giờ đỏ thì chưa chứng minh được gì — nó có thể đang canh một cái
móc đã rụng từ lâu.

#### Lỗi §7.1 bắt được nhờ đúng dòng log thêm hôm trước

Lượt deploy sáng 14/11 trượt `rejoin.mjs`, và dòng log `killid` trả lời dứt khoát: **"đã chém
chết"** — tức chém TRÚNG mà client vẫn vào thẳng trận. Lỗi thật, không phải bài đo chém hụt.

Gốc: `handleDeaths` chỉ cất màn Tổng kết vào `hold` SAU khi hết hoạt ảnh chết (1 giây). Bị
chém ngay lúc đang F5 rồi quay lại sau nửa giây là rơi vào khe đó: `resumeHuman` thấy
`p.Dead` với `h.dead` còn `nil` nên bỏ luôn hold → người chơi vào một TRẬN MỚI, mất cả ván.
Bài test cũ không bao giờ chạm khe này vì nó tick qua hết hoạt ảnh chết rồi mới vào lại.

---

### Lượt 55 — 23/11/2026 · Bài rò rỉ client đo lại từ đầu theo spec v6.57

Chủ dự án viết lại §13.9 sau khi đọc B40. Chẩn đoán của tôi hôm 21/11 — "cổng chập chờn vì
cửa sổ 10 phút quá ngắn" — **chỉ đúng một nửa và tôi đã rút lại nửa kia**: cửa sổ ngắn thật,
nhưng thứ làm sáu lượt đo chênh nhau hơn mười lần (dốc heap 0,19 → 2,00 MB/phút) là **kịch
bản trôi nổi**, không phải nhiễu máy. Mỗi lượt khác số lượt đổi khu, khác khu kết thúc, khác
mật độ người — mà đó chính là những thứ quyết định số đối tượng đang sống.

Kéo dài cửa sổ trên một kịch bản trôi nổi thì chỉ được **một con số nhiễu ít hơn của một thứ
đang đo sai**. Nên việc số 1 là kịch bản, không phải cửa sổ.

#### Ba nguồn xúc xắc phải diệt trước

| nguồn | trước | nay |
|---|---|---|
| Thế giới | mỗi phòng gieo hạt theo `time.Now()` — khác vị trí viên, khác quái, khác bot | cờ `-seed` (0 = ngẫu nhiên như cũ), bài đo luôn truyền 20261123 |
| Lệnh "nhảy khu" | thả người vào GIỮA bản đồ, mà giữa bản đồ có cổng — từ v6.56 cổng bắn đi ngẫu nhiên khắp mạng. Đo thật: **xin sang khu 1 thì đang đứng ở khu 0, 2/4 lần thử** | đặt chân ở điểm xa cổng nhất trong danh sách điểm cố định + nghỉ cổng như vừa qua cổng thật. Đo lại **5/5 đúng khu** |
| Nhân vật đo | đi lại 45 giây mỗi chu kỳ thì đạp trúng cổng, hoặc bị bot hạ → thêm một lần đổi khu và một lần hồi sinh mà kịch bản không đếm | hai lệnh test `nogate` và `invuln`, làm mới mỗi chu kỳ |

Kịch bản cố định sau khi diệt: **chu kỳ 60 giây = 4 mẫu**; đầu chu kỳ nhảy sang khu kế tiếp
(0→1→2→3→4→0…); cứ 5 chu kỳ một lượt chết + vào lại. Cửa sổ đo phút 10–60 chứa **đúng 50
lượt đổi khu và 10 lượt chết**, luôn kết thúc ở **khu 0**. Mỗi khối 10 phút chứa đúng 2 chu
kỳ-chết, nên không khối nào "nặng" hơn khối khác vì rơi vào pha khác của kịch bản.

#### Phép xét: dốc 5 khối + khoảng tin cậy

Không fit một dốc duy nhất trên cả 200 mẫu: sai số chuẩn của OLS giả định mẫu độc lập, mà
heap là tín hiệu răng cưa — hai mẫu cách nhau 15 giây tương quan rất mạnh, nên KTC tính kiểu
đó hẹp giả tạo và cổng sẽ đỏ với mọi build. Năm dốc khối là năm quan sát gần như độc lập, và
**độ phân tán giữa các khối** mới là thước đo thật.

- **ĐỎ**: cận dưới KTC 95% > 0 **và** dốc × 60 phút > 10% mức nền; hoặc mức nền vượt **mốc
  kỷ lục** > 10%; hoặc GPU MB vượt ngân sách thiết bị.
- **VÀNG**: KTC còn ôm qua 0 nhưng dốc dương **3 đêm liên tiếp** → cảnh báo + mở việc điều
  tra, không chặn; đêm thứ 4 vẫn dương → ĐỎ. Đây là lưới bắt rò rỉ chậm (< 0,3 MB/phút) mà
  một đêm không phân giải nổi.
- **Mốc kỷ lục** (`server/data/leak-ratchet.json`): mức nền thấp nhất từng đo, chỉ đi xuống,
  hạ mốc cần 2 đêm xác nhận. Đây mới là cổng chặn cho mức nền — **80 MB ở §13.10 là ĐÍCH**,
  bật nó thành cổng lúc nền đang 137–152 MB thì mọi build đều đỏ (Q54).
- **Sổ tài nguyên** xét bằng dốc tại **cùng một điểm trong chu kỳ** (luôn ngay sau khi vào
  khu 1), kèm KTC. Mọi con số kiểu "n_sprite +1 094 (+31%)" tính bằng hai mẫu tức thời nay
  **ghi là chưa kết luận** — hai mẫu đó chỉ đo "lượt này kết thúc ở khu đông hay khu vắng".

#### Luật 16 đi thẳng vào bài đo

Lượt chạy đầu tiên của hôm nay bắt đầu lúc máy ở 0,44/nhân rồi **rơi vào giữa một đợt
`vitest` của dự án khác chiếm 690% CPU** — FPS tụt từ 55 xuống 20 ngay giữa cửa sổ đo. Mà
tụt FPS thì client tự hạ chất lượng, và hạ chất lượng đổi chính những thứ bài này đếm.

Nay bài đo đọc `loadavg` ở **từng mẫu**: bận > 10% số mẫu trong cửa sổ → in "KHÔNG KẾT LUẬN",
mã thoát 3, **không chặn deploy và cũng không ghi gì vào mốc kỷ lục lẫn sổ đêm**. Một đêm
nhiễu mà hạ được mốc kỷ lục thì mọi đêm sau đều đỏ oan. `tools/leakrepeat.sh` chờ máy rảnh
trước TỪNG lượt và tự chạy lại lượt nào bị nhiễu.

#### Công cụ mới

| công cụ | việc |
|---|---|
| `tools/leakrepeat.sh` | chạy N lượt cùng commit, tự chờ máy rảnh, tự chạy lại lượt nhiễu |
| `tools/browsertest/leakcompare.mjs` | in N dốc + tỉ lệ chênh; > 3 lần = kịch bản chưa cố định thật |
| `tools/browsertest/heapgrow.mjs` | chụp hai ảnh heap đầu/cuối cửa sổ rồi so theo LỚP — bước đi tìm nguyên nhân (việc 7 của v6.57) |

#### v6.58 — ba điều nữa, đều sinh ra từ lỗi `dbg('zone')`

Chủ dự án đọc lỗi đó rồi chốt: nó quan trọng hơn vẻ ngoài, vì **sáu lượt đo cũ chạy trên một
kịch bản gần như không đổi khu**. Ba hệ quả:

1. **Mốc kỷ lục gắn `scenario_version`.** `leak-ratchet.json` và `leak-nights.json` lưu kèm
   tên phiên bản kịch bản; đổi kịch bản → mốc cũ **hết giá trị**, chuỗi dấu bắt đầu lại. Giữ
   mốc của kịch bản dễ thì mọi lượt của kịch bản thật đỏ ngay — đỏ vì lý do sai, và đó là
   cách nhanh nhất để một cổng gác bị tắt.
2. **Lượt đo trên máy bận là KHÔNG KẾT LUẬN, thành luật.** Không chặn deploy, và **không ghi
   mốc kỷ lục, không ghi sổ đêm**: một đêm nhiễu không được hạ mốc hay cắt chuỗi dấu.
3. **Soát cả họ lỗi "thành công giả"**, không chỉ chỗ vừa gãy.

| chỗ | lỗi im lặng | nay |
|---|---|---|
| `netproto.Debug.N` | `int`, nên gói thiếu `n` thành 0 — một giá trị hợp lệ của gần hết các lệnh | `*int`; `zone`, `killid`, `buff`, `exp`, `invuln`, `nogate` **thiếu n là LỖI** và ghi log. Lệnh có mặc định ghi rõ (`sword`/`tien` = 1, `summon`, `max`, `panic`) giữ nguyên |
| `dbg zone` khu không tồn tại | lặng lẽ hiểu thành "khu kế tiếp" | LỖI, không làm gì |
| `drawguard` | đổi khu 6 lượt mà không hỏi lại đã đổi chưa — "0 lỗi vẽ" có thể chỉ là "không đổi khu" | đếm số lượt đổi THẬT (`__stats().zone`); thiếu lượt nào là **ĐỎ** |
| `daily` bước 7, `nocompress` | cùng lỗi, cùng chỗ | đi qua `zoneswitch.mjs`, xác nhận đã sang |
| `gomdon-smooth` | phím `G`/`Space` không ăn → nhân vật đi bộ 195 đv/s → không khung nào vượt trần → in **"ĐẠT: 0 nhảy cóc"**. Bài đo đi bộ rồi phát bằng khen cho netcode lúc chạy nhanh | nhanh nhất < 50% trần → **KHÔNG ĐO ĐƯỢC** (mã 2) |
| `leakcheck` | đếm số LỆNH đã gửi | đếm số lần khu đổi thật trong bảng mẫu + số lần bấm được "Chơi tiếp"; lệch là **KHÔNG KẾT LUẬN** |
| `crashtest`, `rejoin` | — | đã xác nhận hành động từ trước (bộ đếm `guard`, màn Tổng kết); rà lại, không phải sửa |

Bài test mới `debug_needn_v658_test.go` canh đúng cái im lặng đó: `zone` thiếu n không bê
người đi đâu, `zone` có n đi đúng khu, khu không tồn tại không làm gì, `invuln`/`nogate`
thiếu n không đặt mốc nào.

**Và một điều phải nói trước khi đọc số:** lượt đầu của kịch bản mới sẽ cho dốc **cao hơn**
sáu lượt cũ, vì giờ mới có 50 lượt đổi khu thật. Đó không phải tụt lùi của commit nào, và
không được so với khoảng 0,19–2,00 MB/phút cũ.

#### Ba lượt nghiệm thu 60 phút, cùng commit, máy rảnh

Lượt 1 (`20261123_1000-run1`): kịch bản đúng như thiết kế — **50 lượt đổi khu thật trong cửa
sổ** (đếm lại từ bảng mẫu), 10 lượt chết, kết thúc khu 0; máy rảnh suốt (0% mẫu vượt
1,5/nhân, đỉnh 1,31; FPS thấp nhất 42).

| chỉ số | mức nền | 5 dốc khối | dốc TB | KTC 95% | 60 phút |
|---|---:|---|---:|---|---:|
| heapMB | 88,0 | 2,24 · 2,28 · 1,90 · 0,60 · 0,81 | **+1,565** | [0,570; 2,560] | +93,9 MB (+106,7% nền) **ĐỎ** |
| texMB | 29,8 | 0,52 · 0,05 · 0,24 · 0,06 · −0,11 | +0,152 | [−0,149; 0,452] | +9,1 MB — không kết luận |
| texture | 150,2 | 0,98 · 0,64 · 0,42 · 1,47 · 0,12 | **+0,726** | [0,081; 1,370] | +43,5 (+29,0% nền) **ĐỎ** |
| display object | 5 566 | −50,8 · −8,9 · +3,1 · −11,0 · −42,6 | −22,1 | [−51,0; 6,9] | — không kết luận |

Sổ tài nguyên (dốc tại cùng điểm chu kỳ, 10 điểm): **`n_sprite` +8,79/phút [3,75; 13,84]** và
**`n_graphics` +3,02/phút [1,88; 4,15]** — hai dòng duy nhất có KTC không ôm qua 0. Đây là
đầu dây đầu tiên có bằng chứng thống kê cho B38, thay cho con số hai-mẫu đã rút lại.

**Ba lượt xong — kịch bản ĐÃ cố định thật.** Phép nghiệm thu spec đòi là "3 dốc chênh
≤ 3 lần":

| | dốc heap (MB/phút) | KTC 95% | mức nền | một giờ | máy bận | FPS min |
|---|---:|---|---:|---:|---:|---:|
| lượt 1 | **+1,565** | [0,57; 2,56] | 88,0 | +107% nền | 0% | 42 |
| lượt 2 | **+1,317** | [0,40; 2,24] | 112,2 | +70% nền | 2% | 30 |
| lượt 3 | **+1,424** | [0,65; 2,20] | 115,1 | +74% nền | 2% | 35 |
| | **chênh 1,2 lần ✓** | cả ba KTC đều > 0 | chênh **1,31 lần ⚠** | | | |

So với sáu lượt kiểu cũ: **0,19 → 2,00 MB/phút, chênh 10,5 lần**. Cùng một thứ đang đo, chỉ
khác chỗ kịch bản có cố định hay không.

Cả ba lượt: 50/50 lượt đổi khu THẬT trong cửa sổ, 12/12 lượt chết theo kịch bản, **0 lượt
chết ngoài kế hoạch**, kết thúc khu 0, cùng build `01c9408`. Phép kiểm hành động của v6.58
chạy thật trên lượt 3 và xanh — tức là nó không chỉ bắt lỗi trên giấy.

**Cái gì KHÔNG tái lập được, và đó là tin quan trọng:**

- **`texture` không phải tín hiệu.** Lượt 1 dốc +0,726 [0,08; 1,37] (ĐỎ), lượt 2 **−0,567
  [−1,04; −0,09]** (dốc XUỐNG, KTC cũng không ôm 0), lượt 3 +0,607 [−1,29; 2,50]. Ba lượt
  cùng kịch bản cho hai dấu ngược nhau → "texture ĐỎ" ở lượt 1 là nhiễu, không phải rò rỉ.
  Cách đo mới tự chỉ ra điều đó trong ba lượt; cách cũ sẽ chặn deploy vì nó.
- **Mức nền thì CHƯA tái lập được: 88,0 · 112,2 · 115,1 MB (chênh 31%).** Lượt 2 và lượt 3
  khớp nhau tới ~3% (đường heap 10 phút đầu của hai lượt này gần như trùng nhau), riêng lượt
  1 thấp hơn ~24% từ phút 4 trở đi. Hệ quả **đụng thẳng vào cổng mốc kỷ lục**: nếu lượt 1 đặt
  mốc 88 thì lượt 2 và 3 — cùng build, cùng kịch bản, máy rảnh — đều ĐỎ vì "vượt mốc 28%".
  Đã ghi **Q56** để chủ dự án chốt; phương án đang dùng là giữ đúng luật v6.58 (mốc vẫn gác)
  và đề xuất đối xứng hoá: hạ mốc cần 2 đêm, thì **vượt mốc cũng cần 2 đêm** mới đỏ.

**Rò rỉ heap là thật, và nay có con số dùng được:** +1,32…+1,57 MB/phút, KTC của cả ba lượt
đều nằm trên 0, trên một kịch bản 50 lượt đổi khu/giờ. Một ca chơi 2 tiếng là +170 MB.

**Đầu dây duy nhất tái lập được qua cả ba lượt — `n_sprite`:**

| | dốc `n_sprite`/phút | KTC 95% |
|---|---:|---|
| lượt 1 | +8,79 | [3,75; 13,84] |
| lượt 2 | +5,79 | [0,36; 11,22] |
| lượt 3 | +5,84 | [2,77; 8,92] |

`n_graphics` chỉ dương ở lượt 1 ([1,88; 4,15]) rồi mất hẳn ở lượt 2 (+0,28, ôm 0) → không
phải tín hiệu. Vậy thứ đáng đi tiếp là **số sprite ĐANG SỐNG trong cây cảnh tăng ~6/phút tại
cùng một điểm của kịch bản** (~300 sprite sau 50 phút). Lưu ý để khỏi đuổi sai: điểm neo là
"ngay sau khi vào khu 1", nên một phần có thể là khu đó đông dần — đây là đầu dây, chưa phải
nguyên nhân. Bước phân giải: `heapgrow.mjs` (ảnh heap theo lớp) rồi mới tới phép so
`ZONE_MODE=none` ≥ 3 lượt mỗi bên.

#### Nguyên nhân: `Geometry.destroy()` thiếu một tham số — 21,4 MB sau 20 phút

`heapgrow.mjs` chụp hai ảnh heap (phút 10 và phút 30) trên đúng kịch bản cố định rồi so theo
LỚP. Bảng đầu tiên đã chỉ gần như thẳng vào chỗ cần tìm:

| lớp | ΔMB | Δsố |
|---|---:|---:|
| `native:system / JSArrayBufferData` | **+31,9** | +342 (~93 KB/cái) |
| `array:(object elements)` | +4,7 | +10 975 |
| `object:Object` | +0,3 | +10 560 |

Rồi tính **đường giữ từ GC roots** ngay trong tệp ảnh heap (chế độ `--retainers` mới, BFS
đường ngắn nhất — đúng cột "Retainers" của DevTools nhưng chạy được trong cron và dán được
vào báo cáo). 558 ArrayBuffer mới = 37,2 MB, trong đó **416 cái / 21,4 MB (58%) nằm ở đúng
một chỗ**:

```
GC roots → window.kx → scene → app → renderer → buffer
         → _managedBuffers → items[i] → Pt(_data) → Float32Array (264) / Uint16Array (152)
```

`BufferSystem._managedBuffers` là sổ Buffer mà renderer đang giữ. Buffer vào sổ khi nạp lên
GPU và **chỉ rời sổ khi chính nó bị `destroy()`**. Mà `Geometry.destroy()` của Pixi mặc định
`destroyBuffers = false`: nó bỏ geometry và GIỮ Buffer.

`GroundField.setChunks` dựng lại lưới ô nền **mỗi lần camera vượt mép ô** — vài giây một lần
khi đang đi, không phải mỗi lần đổi khu — rồi gọi `old.destroy()`. Mỗi lần như thế bỏ lại 6
Buffer đỉnh + 1 Buffer chỉ số, mỗi cái giữ nguyên TypedArray của nó. Nên **nó rò rỉ theo
THỜI GIAN CHƠI**, và đó là một mảnh câu trả lời cho B38: không cần đổi khu mới rò rỉ.

Sửa: `old.destroy(true)`; và trong `destroy()` (đường đi lúc đổi khu) huỷ geometry bằng tay
trước khi huỷ mesh, vì `Mesh.destroy` chỉ gán `_geometry = null`.

**Vì sao nó sống sót qua mọi lượt đo trước:** 21 MB tích lại mà không một chỉ số nào trong F3
nhúc nhích — Buffer không nằm trong cây cảnh nên `display object` không thấy, không phải
texture nên `texMB` không thấy, và sổ tài nguyên §13.9 chưa có dòng nào cho chúng. Nay sổ
khai thêm **`glBuffers`** = số Buffer renderer đang giữ, và bài hằng đêm xét nó bằng dốc như
mọi dòng khác.

#### Sửa xong vẫn rò rỉ — và nguồn thứ hai lớn hơn: 717 GraphicsContext mồ côi

Đo lại bằng đúng bài ảnh heap trên bản đã sửa: ArrayBuffer **không giảm** (+57,3 MB / 414
cái, so với +31,9 MB / 342 trước đó). Kiểm bundle thật mà trình duyệt nạp —
`visible=s>0,d.destroy(!0)` có trong đó — nên không phải "sửa chưa ăn", mà là **nguồn thứ
nhất đang che nguồn thứ hai**.

Thêm chế độ `--owners` (đếm MỌI cung trỏ tới, không chỉ một đường) rồi lần theo chuỗi:

```
Pt (Buffer, Float32 ~143 KB) ← St (geometry) ← L (Batcher) ← rs (GraphicsContextRenderData)
  ← is (GpuGraphicsContext) ← E (GraphicsContext) ← _managedContexts của renderer
```

Và đây là con số quyết định: **717 trong 1 024 context mới chỉ còn ĐÚNG MỘT thứ trỏ tới —
cái sổ `_managedContexts`**. Không gì trong cảnh giữ chúng nữa, tức là code đã bỏ chúng
đúng; chúng chỉ không bao giờ được HUỶ, mà sổ chỉ nhả khi context bị huỷ (`unload()` phát sự
kiện `unload`). 157 context khác thì sống hợp pháp dưới `mapView.under`.

Gốc: `Container.destroy(options)` truyền nguyên options xuống con, còn
`Graphics.destroy(options)` chỉ huỷ context của chính nó khi **options VẮNG** hoặc có
`context: true`:

```js
if (this._ownedContext && !options)                      // huỷ
else if (options === true || options?.context === true)  // huỷ
```

`destroy({ children: true })` — đọc như "huỷ sâu, huỷ hết" — rơi đúng vào nhánh KHÔNG huỷ.
24 chỗ trong client gọi kiểu đó.

**Một hướng sai đã thử và phải bỏ:** thêm `context: true` vào cả 24 chỗ. Hình vỡ trong 15
giây đầu — texture về **0**, FPS **16**. `entities.ts` CỐ Ý dùng context dùng chung
(`new Graphics(shared('orb:…'))`) để hàng trăm viên Linh khí cùng hình chỉ tốn một context;
`context: true` huỷ luôn cái context người khác đang dùng. Context dùng chung có cache theo
khoá nên nó **không** rò rỉ — thứ rò rỉ là context của riêng từng Graphics.

Nên bản sửa là `destroyDeep(node)` (`client/src/render/destroydeep.ts`): đi từ dưới lên, huỷ
context **khi và chỉ khi** `_ownedContext` có giá trị. 26 chỗ chuyển sang dùng nó, và
`npm run check:destroy` vào chuỗi build để `destroy({children:true})` không quay lại — hai
chữ đó đọc như đã đủ, nên nó sẽ quay lại nếu chỉ sửa rồi đi tiếp.

**Hai bài 16 phút (cùng kịch bản, cửa sổ từ phút 2) — số CHỈ ĐỂ THAM KHẢO**, vì bài ngắn và
một lượt có 12% mẫu máy bận:

| | trước `destroyDeep` | sau |
|---|---:|---:|
| `glBuffers` | +7,2/phút | **+2,8** |
| bể Pixi đang mượn (`poolTotal − poolFree`) | +43,2/phút | **+22,7** |
| `gfxContexts` | (chưa đếm) | +1,5 |
| `heapMB` | +2,97 MB/phút | **+1,49** |

#### Số kết luận: 3 lượt trước × 3 lượt sau, 60 phút, máy rảnh cả sáu

Cả ba lượt sau đều là phép đo sạch: **0% mẫu máy bận**, 50/50 lượt đổi khu thật, 12/12 lượt
chết, 0 lượt chết ngoài kế hoạch, kết thúc khu 0.

| | dốc heap (MB/phút) | mức nền (MB) |
|---|---|---|
| trước (`01c9408`) | +1,565 · +1,317 · +1,424 — **TB 1,435** | 88,0 · 112,2 · 115,1 — **TB 105,1** |
| sau (`ec1780e`) | +0,739 · +0,342 · +0,757 — **TB 0,613** | 79,6 · 96,6 · 90,9 — **TB 89,0** |
| | **−57%** | **−15%** |

Và mức nền thấp nhất đo được (79,6 MB) lần đầu **xuống dưới đích 80 MB của §13.10** — nhưng
một lượt không đủ để chuyển 80 MB thành cổng cứng (spec đòi 3 đêm < 88 MB).

**Vẫn ĐỎ cả ba lượt.** Dốc còn dương chắc chắn (KTC [0,03; 1,44] · [0,03; 0,66] · [0,53;
0,98]) và một giờ vẫn +21…+56% mức nền, trên ngưỡng 10%. Deploy vẫn bị chặn — đúng như chủ
dự án dặn: không chạy lại để mong ra xanh.

Chênh dốc giữa ba lượt sau là **2,2 lần** (vẫn ≤ 3). Đáng chú ý: tín hiệu càng nhỏ thì biên
tương đối càng rộng — 1,2 lần khi dốc ~1,4 MB/phút, 2,2 lần khi dốc ~0,6.

**Một lỗi của chính công cụ so, sửa luôn:** `leakcompare` chấm "chênh 3,7 lần → kịch bản chưa
cố định" cho `texture` — trong khi cả ba lượt texture đều có KTC ôm qua 0, tức cả ba là nhiễu
quanh 0 và tỉ lệ giữa hai con nhiễu thì muốn bao nhiêu cũng được. Nay phép so tỉ lệ chỉ chạy
cho chỉ số CÓ tín hiệu (ít nhất một lượt có KTC không ôm 0).

**Còn lại gì (sổ tài nguyên lượt 3, dốc tại cùng điểm chu kỳ):**

| dòng | dốc/phút | KTC 95% |
|---|---:|---|
| `n_poolTotal` | +31,3 | [18,5; 44,1] |
| `n_poolFree` | +22,4 | [8,0; 36,7] |
| **đang mượn** (`total − free`) | **≈ +9** | — |
| `n_sprite` | +5,5 | [0,5; 10,5] |
| `n_glBuffers` | +1,0 | [−0,2; 2,3] — **đã hết tín hiệu** |

`glBuffers` hết dốc là bằng chứng hai bản sửa đã đóng đúng đường Buffer. Thứ còn lại là
**sprite trong cây cảnh (+5,5/phút) và vật mượn từ bể Pixi mà không trả (+9/phút)** — cả hai
trỏ về code của mình, không phải thư viện. Bước sau: quy số sprite về TỪNG LỚP của cảnh
(`entities` · `rings` · `vfx` · `ambient` · …) để biết lớp nào phình, thay vì đoán giữa 14 lớp.

#### Nguyên nhân 3: lớp BÓNG ĐỔ dùng chung, không ai dọn khi đổi khu

Thêm một dòng sổ cho mỗi lớp cảnh (`L_entities`, `L_rings`, `L_shadows`, `L_vfx`, `L_ambient`,
`L_mapUnder`…) rồi chạy một bài 36 phút. Nó chỉ đúng một chỗ, và với **khoảng tin cậy chặt
nhất trong cả sổ**:

| dòng | TB | dốc/phút | KTC 95% |
|---|---:|---:|---|
| **`n_L_shadows`** | 119 | **+5,35** | **[4,64; 6,06]** |
| `n_sprite` (tổng) | 3 884 | +5,46 | [−6,60; 17,53] — tự nó không kết luận được |
| `n_L_mapDecor` | 2 133 | 0,00 | — |
| `n_L_ambient` | 151 | 0,00 | — |

Gần như TOÀN BỘ phần sprite tăng thêm nằm ở lớp bóng. Lý do: cái bóng của mỗi nhân vật
**không nằm dưới `sp.root`** — nó sống ở `Scene.shadows`, một lớp dùng chung, cố ý, để mọi
cái bóng gom chung một lô vẽ (đo hồi #52: để trong `root` thì lô vẽ không giảm mà còn nhích
lên). Hệ quả không ai thấy được từ chỗ huỷ view:

- `PlayerSprite.destroy()` huỷ `root` → **không chạm tới cái bóng**;
- `Scene.clear()` — chạy **mỗi lần đổi khu** — dọn `entities` và `rings` nhưng **quên
  `shadows`**.

50 lượt đổi khu/giờ × ~5 người đang thấy ≈ đúng +5,35 nút/phút đo được. Mỗi cái bóng mồ côi
vẫn **nằm trong cây cảnh, vẫn giữ texture, vẫn được vẽ**.

Sửa: `PlayerSprite` tự huỷ cái bóng nó sở hữu (`Sprite.destroy()` không tham số nên không
đụng texture dùng chung), và `Scene.clear()` dọn lớp bóng làm lưới thứ hai.

**Đo lại (bài 36 phút, cùng kịch bản, máy rảnh):** `L_shadows` từ TB **119 nút xuống 4**, dốc
**+0,01/phút [−0,21; 0,23]** — đóng hẳn. Và `heapMB` lần đầu **không còn kết luận được là dốc
lên** (+0,924 với KTC [−0,035; 1,882] ôm qua 0).

> **Hai bài 36 phút này là bài CHẨN ĐOÁN, không phải cổng.** Cửa sổ của chúng chỉ 26 phút với
> khối 5,2 phút, nên phần nạp atlas lúc đầu chiếm tỉ lệ lớn hơn hẳn — và đúng ở đó cả hai
> bài đều chấm `texture` ĐỎ (+2,1 và +2,7/phút) trong khi **sáu lượt 60 phút cho 0,1–0,4/phút
> và không kết luận được**. Phán quyết chỉ lấy từ bài 60 phút.

#### Bộ ba thứ ba (sửa cả 3), và một kết luận của tôi phải RÚT LẠI

| lượt | dốc heap | KTC 95% | mức nền | phán quyết |
|---|---:|---|---:|---|
| 1 | +0,979 | [0,54; 1,42] | 80,2 | ĐỎ |
| 2 | +0,749 | [0,12; 1,38] | 93,0 | ĐỎ |
| 3 | +0,588 | [−0,07; 1,25] | 90,2 | ĐẠT |

**Lượt 3 "đạt" không phải bằng chứng rò rỉ đã hết**: dốc của nó vẫn dương và cùng cỡ hai lượt
kia, chỉ là khối thứ ba tình cờ bằng 0,04 nên KTC nới ra ôm qua 0. Ba dốc đều dương → theo
luật thẻ vàng v6.58 thì đây là **thẻ vàng**, và đêm thứ tư còn dương là ĐỎ.

Gộp sáu lượt sau khi sửa: **≈ 0,69 MB/phút, −52%** so với 1,435 trước khi sửa. Bản sửa bóng
đổ **không làm dốc giảm thêm** — nó đóng rò rỉ theo SỐ NÚT, không theo byte: mỗi cái bóng mồ
côi là một `Sprite` dùng chung texture, 300 cái ≈ 0,5 MB.

**Chỗ phải rút lại:** ảnh heap 20 phút cho "200 Buffer mới mà đường giữ duy nhất là
`_managedBuffers`", và tôi đọc nó thành "200 Buffer mồ côi". Sai. Sổ tài nguyên của ba lượt
60 phút cho `glBuffers` dốc **−0,53 / −0,30 / −0,07** — phẳng. Thứ tôi đếm được là "nút MỚI
XUẤT HIỆN", không phải "nút Ở LẠI"; nếu số bị huỷ cũng xấp xỉ bằng đó thì sổ không phình.
Đường Buffer đã đóng; phần +20,7 MB trong ảnh 20 phút phần lớn là **luân chuyển**.

**Bài học về phép đo:** hiệu hai ảnh heap trả lời "cái gì vừa sinh ra", còn "cái gì đang tích
lại" thì phải đọc từ một con số ĐẾM theo thời gian (sổ tài nguyên). Hai câu hỏi khác nhau,
và một cửa sổ 20 phút không tách được chúng.

#### Nguyên nhân 4 (khoanh được, chưa sửa): buffer gom lô của Pixi, `shrinkToFit: false`

Chạy lại cặp ảnh heap với cửa sổ **50 phút** (phút 10 → 60) để phần tích luỹ nổi lên trên nền
luân chuyển: `JSArrayBufferData` **+35,8 MB mà chỉ +74 đối tượng** — tức buffer **phình ra**,
không sinh thêm. Rồi đọc **nhãn mà chính Pixi đặt cho từng buffer**:

| nhãn | số cái | MB (phút 10 → 60) |
|---|---|---|
| `attribute-batch-buffer` | 105 → 141 | **9,18 → 38,60 (+29,4)** |
| `index-batch-buffer` | 105 → 141 | 2,11 → 8,33 (+6,2) |
| mesh · particle (mọi nhãn còn lại) | ~đứng | ~0,00 |

**35,6 trên 35,8 MB nằm ở đúng hai dòng đó.** Chúng là buffer hình học của **Batcher** của
Pixi, tạo với `shrinkToFit: false`: mỗi batcher giữ lô lớn nhất nó từng gặp và không bao giờ
nhả bớt — trung bình 87 KB → **274 KB/cái** sau 50 phút. Bộ dọn rác của Pixi (mặc định
`gcMaxUnusedTime` 60 s) không giúp được, vì chúng được dùng mỗi khung nên không bao giờ "rỗi".
Số batcher tăng theo số **GraphicsContext còn sống**, mà cảnh đang giữ **330–400** context
(riêng `mapView.under` 157: bùn, đường, nước — mỗi hình một `Graphics`).

**Và nó có thể KHÔNG phải rò rỉ.** Dốc giảm dần theo từng khối (lượt 2: 1,60 · 0,77 · 0,60 ·
0,43 · 0,34) — dạng của một đại lượng đang **bão hoà**. Nếu nó dừng quanh ~40 MB thì đây là
**mức nền cao**, không phải rò rỉ vô hạn, và cách xử lý khác hẳn.

#### Kết quả bài 2 giờ (26/11, 02:00 theo cron một lần): **KHÔNG BÃO HOÀ**

Bài chạy sạch: build `1cf13da`, 130 phút, **0% mẫu máy bận** (đỉnh 1,10/nhân), kiểm hành động
**120/120 lượt đổi khu thật** trong cửa sổ và **26/26 lượt chết**, kết thúc khu 0.

Phán quyết theo đúng luật đã ghi TRƯỚC khi chạy (`leaksaturation.mjs`, cửa sổ 40 phút cuối):

| chỉ số | TB | đầu → cuối | dốc/phút | KTC 95% | kết luận |
|---|---:|---|---:|---|---|
| **buffer gom lô (KB)** | 35 902 | 37 736 → **47 422** | **+216,1** | [139,7; 292,5] | **CÒN TĂNG** (+24,1%/40 phút) |
| tất cả buffer (KB) | 36 161 | 37 994 → 47 821 | +217,8 | [141,1; 294,5] | còn tăng |
| bể Pixi đã cấp phát | 4 444 | 4 193 → 4 732 | +13,2 | [13,09; 13,31] | còn tăng |
| **GraphicsContext sống** | 264 | 346 → 363 | +0,96 | [−0,42; 2,33] | **đứng yên** |
| heapMB (đọc kèm) | 117,0 | 112,0 → 123,5 | **+0,208** | [0,166; 0,250] | còn tăng |

**Hai con số nói gần hết câu chuyện:** trong 40 phút cuối, buffer gom lô tăng **+216 KB/phút**
= **+0,21 MB/phút**, và heap tăng **+0,208 MB/phút**. Tức là ở đoạn đã ổn định, **gần như
TOÀN BỘ phần heap còn tăng là buffer gom lô** — không còn nguồn thứ năm nào đáng kể.

**Và nó không phải "nhiều batcher hơn":** số `GraphicsContext` sống **đứng yên** (KTC ôm qua
0). Thứ tăng là **bể `BigPool` đã cấp phát: +13,2 vật/phút với KTC rất chặt** [13,09; 13,31] —
hơn 1 600 vật trong hai tiếng. Mỗi vật mượn mà không trả kéo theo một bộ đệm đỉnh, và
`shrinkToFit: false` nên cái đã phình thì không nhả. Chia ra ≈ **16 KB mỗi vật mượn**.

Dốc heap theo 5 khối (24 phút/khối): **0,73 · 0,56 · 0,37 · 0,27 · 0,22** — giảm dần nhưng
**không về 0**. Đó đúng là hình của một rò rỉ chậm dần, không phải của một đại lượng bão hoà:
dự đoán "nó sẽ dừng quanh 40 MB" của cả chủ dự án và tôi đều **sai**.

→ Theo đúng luật đã chốt: **đây là rò rỉ thật**, nên giờ mới tới lúc bàn cách vẽ — **Q59**.

→ **Q57 — chủ dự án duyệt (v6.59): đo một lượt 2 giờ TRƯỚC, không đụng VFX/decor.**

**Phân định, ghi TRƯỚC khi chạy** (yêu cầu của chủ dự án: "để lượt đo không kết thúc bằng
*có vẻ như*"):

| kết quả | định nghĩa | nghĩa là | làm gì |
|---|---|---|---|
| **BÃO HOÀ** | `glBatchKB` đứng yên trong **≥ 40 phút cuối** dù vẫn đổi khu và vẫn chết | **không phải rò rỉ** — là một khoản đỉnh MỘT LẦN (~35,6 MB) | thêm một **dòng riêng trong bảng ngân sách §13.10**; cách sửa là **chặn trần kích thước lô**, KHÔNG đụng VFX/decor |
| **KHÔNG BÃO HOÀ** | còn dốc dương sau 2 giờ | rò rỉ thật | lúc đó mới bàn tới cách vẽ (gom decor tĩnh / `batchMode`) |

Đo bằng gì: sổ tài nguyên nay khai **`glBatchKB`** — tổng BYTE của buffer có nhãn
`*-batch-*` trong sổ `_managedBuffers`, lấy mẫu mỗi 15 giây. Số CÁI không trả lời được câu
này: ảnh heap 50 phút cho thấy buffer **phình ra** (87 → 274 KB/cái) chứ không sinh thêm.

Dự đoán của chủ dự án: nó bão hoà, vì số vật thể trên màn hình có trần nên lô cũng có trần.
Dự đoán của tôi cùng chiều, nhưng dốc giảm dần theo khối (1,60 · 0,77 · 0,60 · 0,43 · 0,34)
mới chỉ là *gợi ý* bão hoà — một cửa sổ 50 phút không phân biệt được "bão hoà" với "chậm dần
nhưng không dừng".
Sửa VFX/decor dựa trên một đường cong chưa biết có bão hoà hay không là đúng thứ quy tắc 12
cấm ("nút thắt phải có số đo làm bằng chứng, không ghi phỏng đoán").

**Công cụ thêm trong lượt này** (cả hai nằm ở `tools/browsertest/heapgrow.mjs`): `--owners`
(đếm MỌI cung trỏ tới một lớp, để biết một đối tượng còn ai dùng hay đã mồ côi) và bảng
**byte theo NHÃN buffer** — chính bảng nhãn này là thứ cắt được 35,6 MB về đúng một hệ thống
sau khi ba vòng suy luận trước đó chỉ khoanh được "ở đâu đó trong ArrayBuffer".


## 6. Nút thắt đang mở (cập nhật liên tục)

| # | Nút thắt | Ảnh hưởng | Bằng chứng | Trạng thái | Lượt xử lý |
|---|---|---|---|---|---|
| B32 | ~~**Bộ nhớ GPU 281–301 MB, trần §13.10 là 50 MB**~~ | Vượt 5,6× — đúng họ lỗi đã giết tab Safari ở B13 | #42: sổ VRAM theo hạng mục. Nền 69 MB (trần 4) · bộ đệm khung 69 (trần 12) · atlas nhân vật 70 (trần 24) · vật cản/decal 49 (trần 6) | **Đóng (#53)** — máy tính **29,6–34,9 / 50**, điện thoại **25,9–29,8 / 32**. Cổng deploy chặn bằng cả hai con số, đo hai lượt riêng | #42→#53 |
| B33 | **Chữ tốn 6,71 MB VRAM / trần 2 MB** | Đòn bẩy VRAM lớn nhất còn lại; cũng là phần tốn nhất khi hạ trần xuống 32 MB cho điện thoại | #51: móc ngăn xếp vào `document.createElement` → 6 tấm 512² đều do `CanvasPool` cấp cho `Text`; Pixi làm tròn cỡ canvas chữ lên luỹ thừa 2 nên một dòng tên 300×40 ăn trọn 512² | **Mở** — cách sửa là mục 5 của §13.10: gom chữ/số bay/emote vào MỘT atlas động trần 2 MB (hoặc `BitmapText` dùng chung một font atlas) | – |
| B31 | **Hai bài đo cũ KHÔNG dùng để so hai bản build** | Một lượt tối ưu có thể "chứng minh" được bất cứ điều gì | #39: `ringcost` ba lượt cùng build cho 19,79 · 0,55 · −0,40 ms; `weakperf` hai lượt liên tiếp cho 185 lô vẽ / 47 FPS rồi 447 lô / 23 FPS | **Đóng (#39)** — mọi phép so A/B chuyển sang cảnh thử (`scenebench.mjs`, `scenediff.mjs`). `weakperf`/`ringcost` giữ nguyên vai trò "người chơi thật gặp gì" | #39 |
| B39 | **JS heap nền ~137 MB — mục tiêu §13.10 là ≤ 80 MB** | Vượt gần gấp đôi NGAY TỪ LÚC MỚI ỔN ĐỊNH, không cần rò rỉ gì thêm | Lượt 30 phút chuẩn, máy rảnh (0,4/nhân): heap cửa sổ ổn định **TB 136,9 · đỉnh 153,5**. Trước 21/11 **không bài đo nào canh con số này** — cổng §13.9 chỉ hỏi "có tăng không", nên một build đứng yên ở 190 MB vẫn qua | **Mở** — chủ dự án chốt (v6.57, Q54): 80 MB là **đích**, KHÔNG phải cổng; cổng chặn cho mức nền là **mốc kỷ lục ±10%** (`server/data/leak-ratchet.json`, chỉ đi xuống, hạ mốc cần 2 đêm). Bật 80 MB thành cổng lúc nền đang 137–152 MB thì mọi build đều đỏ và cổng hết tác dụng báo hiệu. Chuyển thành cổng cứng khi nền < 88 MB ba đêm liền | #55 |
| B40 | **Cửa sổ 10 phút quá ngắn để kết luận về heap — cổng sẽ chập chờn** | Cùng một build, cùng kịch bản, lúc ĐẠT lúc TRƯỢT | Sáu lượt cùng kịch bản 30 phút/50 lượt đổi khu: dốc heap **0,19 · 0,25 · 0,61 · 0,92 · 1,17 · 2,00 MB/phút**, trong khi nhiễu trong cửa sổ luôn ±13–15 MB. Tức tín hiệu 10–20 MB nằm gọn trong biên nhiễu 30 MB | **ĐÓNG (#55)** — nguyên nhân chính KHÔNG phải cửa sổ ngắn mà là **kịch bản trôi nổi**; cố định kịch bản + cửa sổ 60 phút + dốc 5 khối với KTC. Nghiệm thu 3 lượt cùng commit: dốc heap **+1,565 · +1,317 · +1,424 MB/phút, chênh 1,2 lần** (kiểu cũ: 0,19–2,00, chênh 10,5 lần). Cổng nay phân biệt được tín hiệu với nhiễu — `texture` đỏ ở lượt 1 nhưng dốc XUỐNG ở lượt 2, tức nó chưa bao giờ là rò rỉ. **Còn một phần chưa tái lập: MỨC NỀN chênh 31% giữa ba lượt → đụng cổng mốc kỷ lục, xem Q56** | #55 |
| B38 | **Heap JS tăng theo SỐ LƯỢT ĐỔI KHU, không phải theo thời gian** | Phiên đổi khu nhiều thì phình; phiên bình thường gần như phẳng | Hai lượt cùng build, máy rảnh: **50 lượt đổi khu / 30 phút → +0,19 MB/phút** (nhiễu ±13,9 — tức gần như phẳng, ĐẠT); **100 lượt / 52 phút → +1,17 MB/phút** (+37,4 MB). Chia ra ≈ **0,6 MB mỗi lượt đổi khu**. Texture và GPU MB sạch ở cả hai lượt | **Mở — đã tìm ra MỘT nguyên nhân thật và sửa, đang đo lại** (chủ dự án chốt v6.57/58). Kịch bản cố định, 3 lượt 60 phút cùng commit, máy rảnh: dốc heap **+1,32…+1,57 MB/phút, KTC của cả ba đều > 0** → một ca chơi 2 tiếng là +170 MB. Đầu dây duy nhất tái lập qua cả ba lượt: **`n_sprite` +5,8…+8,8/phút** (KTC > 0 cả ba), tức ~300 sprite sống thêm sau 50 phút tại CÙNG một điểm kịch bản; `n_graphics` chỉ dương ở lượt 1 nên không phải tín hiệu. Ảnh heap + đường giữ từ GC roots: **416 Buffer treo trong `BufferSystem._managedBuffers`, 21,4 MB sau 20 phút** = 58% phần ArrayBuffer tăng thêm. Gốc: `Geometry.destroy()` mặc định KHÔNG huỷ Buffer, mà `GroundField.setChunks` dựng lại lưới ô nền vài giây một lần khi đang đi → rò rỉ theo THỜI GIAN CHƠI, không cần đổi khu. **Đã sửa HAI nguyên nhân** — (1) `Geometry.destroy()` không huỷ Buffer (`old.destroy(true)`); (2) `destroy({children:true})` không bao giờ huỷ `GraphicsContext` → 717 context mồ côi, nay dùng `destroyDeep` (huỷ context RIÊNG, giữ context DÙNG CHUNG) + cổng `check:destroy`. Đo 3 lượt × 60 phút mỗi bên, máy rảnh cả sáu: dốc heap **1,435 → 0,613 MB/phút (−57%)**, mức nền **105,1 → 89,0 MB (−15%)**. **Vẫn ĐỎ** (KTC còn dương, một giờ +21…+56% nền). Còn lại: `n_sprite` +5,5/phút và vật mượn từ bể Pixi +9/phút; `glBuffers` đã hết tín hiệu. Bước sau: quy sprite về từng LỚP của cảnh | #55 |
| B37 | **`gomdon-smooth` thỉnh thoảng thấy 1 khung đứng hình trên 300** | Chặn một lượt deploy dù mã client không đổi | 16/11: lượt deploy của `7c1a3e0` (chỉ sửa tài liệu + một chốt chỉ chạy ở dev) trượt với "1 đứng hình", máy ở 0,35/nhân. Chạy lại cùng build, máy rảnh: 0/300 và 0/138 | **Mở** — KHÔNG nới ngưỡng 0/0: một khung đứng giữa lúc chạy nhanh là thứ người chơi thấy. Cần tìm xem nó có cùng họ với B36 không (cùng là "vòng vẽ mất một khung mà không có lỗi nào"). Trước mắt: trượt thì chạy lại, và ghi lại mỗi lần gặp | – |
| B36 | **Khựng 8–87 giây, không lỗi, không đổi khu, VRAM bình thường** | Người chơi đứng hình giữa trận; chưa biết vì sao nên chưa sửa được gì | 13/11: 3 mẫu trong một phiên (29 139 / 7 942 / 1 618 ms `frame_p95`). 14/11: 1 mẫu nữa (87 679 ms), 30 giây sau một `watchdog_restart` cùng phiên | **Mở** — 14/11 thêm sự kiện `long_frame` (khung > 2 giây, bỏ qua quanh lúc tab ẩn/hiện) kèm breadcrumb 30 việc gần nhất, vì số liệu mẫu nói "lúc đó có một khung 87 giây" rồi dừng ở đó. **Không đoán thêm cho tới khi bắt được một lần tái diễn có breadcrumb.** | – |
| B35 | **`frame_max` một mình là chỉ số VÔ DỤNG** | Đã suýt kết luận sai về "đứng hình" hai lần | Có mẫu `frame_max = 56 844 164 ms` = 15,8 giờ — một tab để qua đêm. Trình duyệt dừng `requestAnimationFrame` khi tab chạy nền, nên khung đầu tiên lúc quay lại dài bằng cả quãng vắng mặt | **Đóng (#54)** — mọi phép lọc "đứng hình" phải dùng `frame_p95`, bỏ 30 giây đầu phiên và bỏ mẫu cách `tab_hidden`/`tab_visible` dưới 25 giây. `long_frame` áp đúng luật đó ngay trong client | #54 |
| B34 | ~~**Chữ tốn 8,78 MB VRAM**~~ — **đóng (#53)**: 8,78 → 1,70 MB | Trần 2 MB; cũng là chỗ chặn đường xuống 32 MB cho điện thoại | #51: `CanvasPool` của Pixi làm tròn cỡ canvas chữ lên luỹ thừa 2, một dòng tên 300×40 ăn trọn 512² | **Đóng (#53)** — một `BitmapFont` cho cả game, `resolution` 1, `padding` 2; nhãn Bó Kiếm đổi từ `Text` sang `BitmapText` | #53 |
| B30 | **Lượt vẽ của Pixi là toàn bộ nút thắt máy yếu, và vòng kiếm KHÔNG còn là phần chính của nó** | Mục tiêu CPU 6× p50 ≥ 30 FPS chưa đạt (đang 23) | #38: ở CPU 4×, tắt SẠCH mọi vòng kiếm thì Pixi vẫn vẽ **19,77 ms** (bật: 19,96). Ở CPU 6×: khung 43,5 ms = Pixi vẽ 21,7 + JS game 3,6 + ~18 ms của trình duyệt. Mọi cột JS cộng lại chưa tới 4 ms | **Phần lô vẽ đóng (#52)** — cảnh thật **704 → 150** lô, cảnh thử đông **184 → 61**. Thủ phạm không phải cây cảnh mà là chế độ alpha: KTX2 khai "chưa nhân alpha" còn canvas khai "đã nhân", nên mỗi lần xen kẽ là một lần đổi phép trộn. Còn mở phần FPS máy yếu: chưa đo lại CPU 6× sau lượt này | #38, #52 |
| B29 | **Nợ phép đo trước/sau cho PixiJS 8.22 → 8.23** | Không biết bản nâng làm FPS tốt lên, xấu đi, hay không đổi — đang deploy mà không có số | #37: máy ở load/nhân 2,17–3,87 suốt ngày 12/11, luật 16 cấm kết luận | **Đóng (#40)** — đo trên cảnh thử, 3 vòng xen kẽ, máy rảnh: FPS 60 ở cả hai bản và cả ba mức CPU; chênh Pixi vẽ 0,08–0,63 ms, nhỏ hơn biên dao động trong cùng một bản (≈1 ms). Giữ 8.23 vì hai thay đổi của nó là sửa lỗi | #40 |
| B28 | **Rò rỉ bộ nhớ SERVER: 7 MB/phút, 420 MB sau một giờ** | Tiến trình chết trên VPS 1 GB trước khi hết một ca chơi | #36: `cmd/leakcheck` 25 phút → heap 8,2 → 159,0 MB tuyến tính. `pprof -inuse_objects`: `addAmbientOrb` giữ 309 477 object trong khi thế giới chỉ có ~27 000 viên sống | **Đóng (#36)** — hai con trỏ bỏ quên ngoài `len` (`itemGrid.remove`, `Manager.tryClose`). Đo lại 60 phút / 2 703 lượt vào-ra: heap mỗi phòng +2,9 %, hết người thì về 0,92 MB | #36 |
| B27 | **Server game chạy chung máy với việc nặng của người khác** | Mọi số tick đo trên `:9999` đều có thể là số của CÁI MÁY chứ không của game | #35: server dùng **5% của một nhân** (pprof 1,88 s / 30 s) trong khi máy ở load 47, CPU 89,6%, swap 2 GB cạn — và tick p95 vẫn 17 ms. Mọi hệ thống trong tick đều có `max` 5–20 ms dù TB 0,04–0,17 ms | **Mở** — bộ thu gom §12 nay ghi `load1`/`cpu_pct` máy cạnh tick, và cảnh báo tự nói "có thể do máy bận". Muốn số tick sạch thì phải tách server sang máy riêng, hoặc đo lúc load/nhân < 0,5 | #35 |
| B26 | **Đường GỬI GÓI là chỗ tốn nhất còn lại khi đông** | Trần người chơi mỗi phòng | #35 pprof sau tối ưu (S13, 110 nhân vật): `snapshotFor` **32% CPU**, trong đó `diffItems` 21%. Trong khu nặng: gửi gói 0,57 ms/tick (31%), va chạm 0,98 ms (54%) | Mở — `diffItems` đã qua hai lượt tối ưu (xem ghi chú trong `broadcast.go`); lượt sau phải nhắm vào SỐ VIÊN gửi đi (4 900 viên/khu) chứ không vi chỉnh vòng lặp | – |
| B25 | **Ngưỡng cảnh báo tick 3,5 ms nổ 37,9% thời gian** | Cảnh báo nổ hơn một phần ba thời gian là cảnh báo không ai đọc nữa | #34: 4 963 dòng khu-có-người, 1 883 dòng vượt 3,5 ms. Thiên Đình riêng nó vượt 61,3% vì sàn bot 30 | Mở — hoặc nâng ngưỡng, hoặc đặt ngưỡng RIÊNG theo khu | – |
| B24 | ~~**Khu đông có thể đã đắt lên từ 06/11 (v6.48 §6.3)**~~ | – | #34 nghi kỹ năng v6.48; #35 đo thẳng: cột **kỹ năng 0,00–0,01 ms/tick** trong cả S13 lẫn trên `:9999`. Phần đắt là va chạm (54%) và gửi gói (31%), cả hai có từ trước 06/11 | **Đóng (#35)** — không phải kỹ năng. Phần tick tăng còn lại quy về B27 (máy bận) và B26 (gửi gói) | #35 |
| B23 | **Rò rỉ texture: càng chơi lâu bộ nhớ GPU càng phình, 120 MB → 1,4 GB** | Người chơi lâu bị `gpu_pressure`, tự hạ chất lượng rồi **mất ngữ cảnh WebGL** (màn hình trắng / tab bị thu hồi). Trên iPhone là bị Safari giết tab | Telemetry build `ec38aee`: một phiên 55 phút **1 431 MB / 13 736 texture**; 3 phiên dài khác 812–1 117 MB. `TEXLEAK` tái hiện được: +91 texture/phút, nhóm phình là `mapview.noiseMask` | **Đóng (#33)** — mặt nạ nền huỷ theo ô, `MapView.destroy()` khi đổi khu. Đo lại 14 phút: không còn xu hướng tăng | #33 |
| B22 | **Trong cột "người", VÒNG KIẾM và LỚP TRẠNG THÁI ăn 2/3 thời gian** | Máy yếu tụt FPS khi đông người | `weakperf.mjs` (bảng mốc CON, 11/11): CPU 4× cột `players` 4,96 ms, chia ra thân 0,46 · bảng tên 0,41 · **vòng kiếm 1,35** · **trạng thái 1,42**. Bảng tên luôn rẻ nhất | **Đóng (11/11)** — xem lượt #28 ngay dưới: vòng kiếm thành container chỉ xoay, lớp trạng thái chỉ vẽ lại khi đổi | #28 |
| B21 | ~~"Nhìn người chạy nhanh từ tab khác nhảy cóc 3,5%"~~ — **lỗi PHÉP ĐO** | Đã đuổi theo một con số sai suốt hai lượt | Bài cũ lấy vị trí sprite theo nhịp `rAF` của chính nó rồi chia cho giờ máy; nhịp ấy lệch nhịp vẽ của game nên một khung đo "thấy" hai khung vẽ gộp lại. Cùng một lượt: 2 807 đv/s theo nhịp bài, 816 đv/s theo VẾT trong vòng vẽ, trong khi cặp gói đang nội suy chỉ đi 939 đv/s (trần 975) | **Đóng (Q48)** — client ghi vết (thời điểm vẽ, x, y, tốc độ dữ liệu) trong chính vòng vẽ; đo lại 3 lượt máy rảnh: 0 nhảy cóc, 0 đứng hình. Cổng deploy canh 0/0 | Q48 |
| B20 | **S1 p95 4,01 ms ở lượt #26 (sát trần)** | Có thể là thoái lui, có thể do máy bận | Lượt #26: máy chạy song song 2 agent; #22 cùng máy 2,37 ms · **#27 máy rảnh: 1,38 ms** | **Đóng** — do máy bận, không phải thoái lui | #27 |
| B19 | **Phòng 50 người: khu có 10 Đạo Tổ chụm vượt p95 4 ms trên staging** | Chưa mở được giới hạn 50 trên staging (§9.1) | Lượt #24: S12 trên staging p95 khu nặng nhất 5.19 / 4.28 / 5.16 ms; máy dev 2.02 ms | **Đóng theo quyết định (v6.28, Q35)** — trần là cấu hình theo máy: production 50 (đạt 2.02 ms), staging 20. Trang admin cảnh báo vàng nếu đặt trần cao hơn mức đã qua loadtest. Tối ưu khu Đạo Tổ chụm vẫn là việc nên làm nếu muốn staging lên 50. | #24 |
| B17 | **Chưa có số đo máy yếu THẬT cho mức chất lượng mặc định** | Không xác nhận được mục tiêu điện thoại p50 ≥ 40 / p1 ≥ 25, PC p1 ≥ 30 | Lượt #23: trên RTX 3060 + CPU 4× mọi mức đều 60 FPS; telemetry 31/10 lẫn phiên máy | Mở — chờ ≥ 5 phiên người thật ở build `≥ 20261101_16xx`, đọc `perfreport --real` mục 3 + 8 | – |
| B18 | **`TestRemovalReportedEvenWhenSlotReused` chập chờn** | CI đỏ ngẫu nhiên | Trượt 1/6 lần trên code CŨ (`367eb68`), không liên quan respawn; lượt #25 trượt 1/30 lần (`2d326ea`) ở bước "chưa nhặt được viên cũ" — nghi vị trí thả viên rơi vào vật cản của bản đồ ngẫu nhiên | Mở | – |
| B1 | ItemsAdded dồn 1 gói khi camera lùi xa | Gói 38 KB, nghẽn mạng yếu | Lượt #0 | **Đóng** — gói 38.3 → 6.8 KB | #4 |
| B2 | Server tick vượt ngân sách khi 10 Đạo Tổ chụm | Lag server | Lượt #0 | **Đóng** — tick 11.45 → 1.56 ms | #4 |
| B3b | **Chỉ số respawn DAO ĐỘNG MẠNH giữa các lượt** | Phương pháp đo | Cùng một bản build, 8 lượt `flicker.mjs` ra 0,0,0,2,3,1,0,0. Và `netcode-bench` cũ **không bao giờ ép được entity quay lại khung nhìn**, nên số respawn = 0 của nó là con số hiển nhiên, không chứng minh gì. | **Đóng (#22)** — kịch bản WANDER (`respawn-wander.mjs`, 60 bot, 4 tab × 120 s) ép được entity ra/vào thật và tách nguồn: trước 31 (26 hết hạn, quái 28/30 lần tách), sau 2 (cả hai do Despawn đúng luật). Gốc: trạng thái gửi theo mép khung nhìn, không theo lớp trễ AOI | #22 |
| B3 | Nhấp nháy + placeholder khi entity vào khung | Hình ảnh | Trên `:9999` THẬT, 16 lượt `flicker.mjs` sau bước 2b: **placeholder 0/16 lượt** (trước 2b: 252/0/24/4/0), **respawn 2/16 lượt có đúng 1** (trước 2b ~1.0/30s, trước 2a 38/30s) | **Đóng hẳn (#20).** Sau Protocol v2, `netcode-bench` 3 lượt: **respawn 0/3 lượt với 5 lần quay lại THẬT**, placeholder **0 / 8 707 khung**, nhấp nháy do `Despawn` 0, do luật hết hạn 2 giây 0. | #5, #7, #8 |
| B12 | **Trang quản trị đọc trạng thái phòng từ goroutine HTTP** | **Sập server**, không phải chậm | `go test -race ./internal/room/` trên bản cũ: DATA RACE ngay lượt đầu. `Room.Clients()` và `collectStats()` duyệt `z.clients` / `g.Players` / `g.Obstacles` trong lúc goroutine phòng ghi vào — Go dừng hẳn chương trình với "concurrent map iteration and map write". Dashboard làm mới 2 giây/lần từ A1, nên chỉ cần một người bấm Vào trận đúng nhịp. | **Đóng (#18)** — mọi lần đọc đi qua `Room.Query`, chạy trên chính goroutine phòng giữa hai tick. Test giữ: 248 lần đọc song song với 120 lượt vào/ra, `-race` sạch. | #18 |
| B15 | **Mỗi khung tốn 41 ms trên máy yếu (CPU 4×), FPS p10 24,3 < 40** | Người chơi máy cũ thấy giật | Hồ sơ CPU (S11, 40s, Đạo Tổ 1050 kiếm): `(program)` 15,8% · `RenderTargetSystem.Ge` 6,4% · `_getGlobalBoundsRecursive` 4,3% · `collectRenderablesSimple` 4,2% · `packIndex`/`packAttributes`/`packQuadAttributes` ~6% · `set font` 1,7%. **Không có hàm nào của mã game trong top 22.** Toàn bộ là PixiJS duyệt cây cảnh và gom batch, tỉ lệ với số sprite (2 724 sprite, 341 draw call). | **Mở** — hướng sửa là giảm SỐ SPRITE/kích thước cây cảnh (vòng 1 050 kiếm là nguồn chính), không phải tối ưu mã game. Chưa làm: đó là một lượt tối ưu riêng. | – |
| B16 | ~~Giải mã gói trên luồng chính~~ — **không phải nút thắt** | – | Đo S11: giải mã 0,00 ms/khung. Protocol v2 làm nó gần như miễn phí (gói nhị phân 0,3 KB). | **Đóng** — Web Worker giải mã gói (CHANGES_v4 mục 25) **bỏ hẳn**: chuyển 0 ms sang luồng khác chỉ thêm một lớp sao chép bộ nhớ. Chủ dự án duyệt 31/10. | – |
| B13c | **Số đo S9 dao động mạnh theo tải máy và số nhân vật trên màn hình** | Phương pháp đo | Cùng một build, hai lượt cách nhau 20 phút: **95,8 MB / 149 texture** (máy rảnh) và **140,2 MB / 230 texture** (máy đang chạy bài 10 tab, FPS tụt còn 2,1). Nhả atlas cần vòng vẽ chạy và cần 10 giây rảnh; máy 2 fps thì gần như không có nhịp nào để nhả. | **Mở** — S9 chỉ so được khi máy ở cùng trạng thái. Nên ghi kèm "máy rảnh / máy bận" vào mỗi dòng, như quy tắc vàng §1 đòi với kịch bản. | – |
| B13b | **Chưa đo lại được trên iPhone THẬT sau khi sửa** | Không biết 216 MB đã xuống chưa | Giả lập WebKit cho 95.8 MB (từ 113.5), nhưng nó chỉ có 2–3 nhân vật trên màn hình còn máy thật ghi `chars:7`. Con số giả lập chứng minh CƠ CHẾ chạy, không chứng minh mục tiêu ≤ 180 MB lúc đông người. | **Mở** — cần một lượt chơi thật trên iPhone rồi đọc `/admin/#errors`. | – |
| B13 | **iPhone thật chạm 216 MB / trần 256 MB, và hạ chất lượng KHÔNG giải phóng texture** | Safari iOS thu hồi tab → người chơi thấy "luôn bị lỗi" | Sự kiện `gpu_pressure` từ máy thật, build `20261031_1050_e9267eb` (tức là **đã có** bản giảm bộ nhớ 76cc1e8): `texMB 214, q="Vừa"` rồi `texMB 216, q="Thấp"` cách nhau vài giây — tự hạ chất lượng xong bộ nhớ **tăng**, không giảm. 7 nhân vật đã nạp (`chars:7`); mỗi atlas nhân vật là phần lớn chi phí. Giả lập WebKit trên bản hiện tại: 113 MB với ít nhân vật hơn. | **Đóng (#20)** — `assets.keepChars` nhả atlas không ai dùng (trễ 10s; chạm trần thì nhả ngay), và `destroy(true)` huỷ cả ảnh nguồn nên `texMB` giảm thật. Giả lập WebKit: 113.5 → 95.8 MB, texture 218 → 149. Xem B13b về việc đo lại trên máy thật. | #20 |
| B14 | **`perfStats().fps` luôn bằng 0 với người chơi thường** | Bằng chứng gửi về server thiếu đúng con số cần nhất | Mọi sự kiện `gpu_pressure` từ máy thật đều ghi `"fps":0`, kể cả lúc máy đang tụt khung. Nguyên nhân: bộ đếm khung nằm trong `perfLine`, mà `perfLine` chỉ chạy khi mở overlay F3. | **Đóng (#19)** — dời `sampleFps` vào vòng vẽ. Đo lại trên WebKit: 0 → 9,3. | #19 |
| B11 | **Gói "xem bản đồ trực tiếp" 398 KB** | 2 admin xem = 3,9 MB/giây; tick +0,498 ms (vượt trần §11 là 0,3) | Bản đầu gửi 6 300 viên dạng `{"x":9761.202420898862,…}`. Đo bằng `livemap.mjs`. | **Đóng (#18)** — lượng tử hoá 16 đơn vị + mảng số phẳng theo loại + gộp ô trùng: **398 → 50,8 KB**, tick **+0,498 → +0,005 ms**. Số viên thật vẫn gửi riêng (`n_items`) nên không im lặng giấu mất gì. | #18 |
| B4 | Băng thông game thật 61.7 KB/s | Mạng yếu | Lượt #0b | **Đóng (#20)** — sau Protocol v2, S2 đo lại: đỉnh tab Đạo Tổ **23.4 KB/s** (trước 45.5; ngân sách 40), trung bình 6.8. Snapshot đỉnh 2.0 KB, trung bình 0.3. | #20 |
| B5 | Gói snapshot 6.8 KB vs ngân sách mới 6 KB | Mạng yếu | Lượt #4 | Mở — cần Protocol v2 nhị phân (NETCODE bước 3) | – |
| **B6** | **Bài đo S3 không nâng được Đạo Tổ**; draw call đọc ra 0 | Không đánh giá được kịch bản nặng trên mạng yếu | Lượt #4 | Mở — **phải sửa trước khi tin số S3** | – |
| B7 | Lần tải đầu 77,4 MB / 547 tệp trước khi hiện trang chủ | Người chơi chờ rất lâu rồi bỏ | Lượt #9a (`assets:size`) | **Đóng** — gói chặn 7,02 MB, vào trận 8,3 s ở 10 Mbps | #9 |
| **B8** | Dư ngân sách gói chặn chỉ còn **0,98 MB**; `zone_thien_dinh` chiếm 3,24 MB | Thêm một khu hoặc một bộ vật cản mới là vượt 8 MB | Lượt #9b | Mở — `assets:budget` sẽ chặn build khi vượt, nên không lọt ra người chơi được. Cắt tiếp: khung `break`/`regrow` 2,6 MB sang tải nền, hoặc `obstacles` `maxPx` 512 → 384 | – |
| **B9** | Fast 4G (4 Mbps) vào trận **16,4 s** | Người chơi mạng yếu | Lượt #9b | Mở — **ngoài** ngân sách §13.7 (dòng ngân sách ghi 10 Mbps), ghi lại để không ai tưởng đã xong | – |
| **B10** | **Bộ nhớ GPU 1,4–1,9 GB** vì mặt nạ nền map-sized 16 384² | iPhone Safari giết tab → "luôn bị lỗi" | Lượt #11 (`render/gpumem.ts`) | **Đóng** — 150 MB đỉnh, dưới ngân sách iOS 256 MB | #11 |
| **B11** | Draw call **266** ở chỗ đông trên điện thoại (ngân sách < 200) | Chi phí của việc chia ô nền | Lượt #11 | Mở — gộp ô nền trộn hoặc bake sẵn | – |
| **B12** | Chưa chạy được **WebKit thật**, chỉ Chromium giả lập iPhone | Không xác nhận được hành vi Safari | Lượt #11 | Mở — cần `sudo apt-get install -y libavif16` | – |
- **B21 (mở 02/11)** — Thiên Đình với sàn 30 (S13): p95 3.2–3.75 ms, biên ~7% so với 4 ms.
  Bằng chứng: #28. Chưa tối ưu; theo dõi tick theo khu trên dashboard admin, quá 4 ms thì hạ
  sàn Thiên Đình trong admin (áp dụng ngay).

## 7. Quy tắc cho agent
1. **Đo trước, rồi mới sửa.** Mỗi lượt tối ưu bắt đầu bằng 1 dòng "Trước" (hoặc dùng dòng mốc gần nhất cùng kịch bản nếu chưa đổi code).
2. Sau mỗi lượt: thêm dòng vào §3, thêm khối chi tiết §5, cập nhật §6, ghi dòng CSV vào `docs/perf_log.csv`.
3. Nút thắt phải có **bằng chứng số** (pprof top 10, F3, kích thước gói) — không ghi phỏng đoán.
4. Lượt làm **xấu đi** chỉ số nào (dù vì lý do đúng, như thêm VFX) vẫn phải ghi rõ, kèm lý do chấp nhận.
5. Viết lệnh `npm run perf:report` (hoặc `go run ./cmd/perfreport`) chạy S1–S3 và in sẵn 1 dòng bảng §3 + 1 dòng CSV, để việc ghi sổ không phụ thuộc chép tay.

## 8. Định dạng CSV (`docs/perf_log.csv`)
```
run,date,commit,label,scenario,tick_avg_ms,tick_p95_ms,cpu_pct,kbps_avg,kbps_peak,pkt_max_kb,ping_p95_ms,fps_avg,fps_low1,draw_ms,draw_calls,sprites,tex_mb,placeholder_frames,respawn_per_min,zone_switch_cached_ms,zone_switch_cold_ms,deaths_per_bot_5min,blocking_mb,total_dl_mb,ttp_10mbps_s,ttp_4mbps_s,ttp_cached_s,notes,n_sessions
```

`n_sessions` chỉ có nghĩa với S6 (số phiên người thật gộp vào dòng đó); các kịch bản khác để TRỐNG, không điền 0 — "không áp dụng" và "0 phiên" là hai chuyện khác nhau.
