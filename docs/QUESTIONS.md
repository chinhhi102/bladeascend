# Câu hỏi chờ chủ dự án quyết

> Claude ghi vào đây khi gặp chỗ cần quyết mà không muốn tự đoán (CLAUDE.md luật 10).
> Câu nào trả lời xong thì chuyển sang `docs/QUESTIONS_DONE.md`.

Bối cảnh chung: lượt cuối 01/11/2026; cập nhật 02/11: Q37–Q42 đã xong (spec v6.35). Chi tiết từng dòng: `docs/SPEC_AUDIT_v630.md`.
Mỗi câu ghi **phương án đang dùng** (an toàn, không đổi luật) — anh chỉ cần trả lời nếu muốn khác.

## Q59 — bài 2 giờ đã chạy: buffer gom lô KHÔNG bão hoà. Sửa cách vẽ hướng nào?

**Phán quyết đã có, theo đúng luật ghi trước khi chạy** (26/11, 130 phút, máy rảnh 0% mẫu
bận, 120/120 lượt đổi khu): **KHÔNG BÃO HOÀ**. Chi tiết ở `PERF_LOG` lượt #55.

| trong 40 phút cuối | số |
|---|---|
| buffer gom lô | **+216 KB/phút**, KTC [139,7; 292,5] → 47,4 MB ở phút 130 |
| heap | **+0,208 MB/phút** — gần như TOÀN BỘ là buffer gom lô |
| `GraphicsContext` sống | **đứng yên** (KTC ôm qua 0) |
| bể `BigPool` đã cấp phát | **+13,2 vật/phút**, KTC [13,09; 13,31] |

Dự đoán "nó sẽ bão hoà" của cả anh và tôi đều **sai**: dốc giảm dần (0,73 · 0,56 · 0,37 ·
0,27 · 0,22 MB/phút theo khối) nhưng không về 0.

**Chẩn đoán:** không phải "nhiều context hơn" (số context đứng yên). Thứ tăng là **vật mượn
từ `BigPool` mà không trả: +13,2/phút**, hơn 1 600 vật trong hai tiếng, mỗi vật ≈ 16 KB bộ
đệm. `shrinkToFit: false` nên cái đã phình không nhả. Tức là ở đâu đó trên đường vẽ Graphics,
Pixi lấy `GraphicsContextRenderData` từ bể rồi **không trả lại**.

**Phương án đang dùng:** chưa đụng gì — §13.9 vẫn ĐỎ vì cổng dốc, deploy vẫn bị chặn.

**Ba hướng, và tôi đề xuất (a):**

- **(a) Giảm số Graphics phải gom lô — việc của MÌNH, không phải của thư viện.** Riêng
  `mapView.under` đang giữ ~157 `Graphics` (bùn, đường, nước — mỗi hình một cái). Chúng là
  hình TĨNH: nướng một lần thành texture/sprite thì không còn đi qua đường gom lô nữa.
  `entities.ts` đã làm đúng kiểu đó cho hàng trăm viên Linh khí (context dùng chung) và nó
  chạy tốt. **Đổi cách vẽ nền → có thể lệch hình một chút, nên cần anh duyệt** (có
  `scenediff` canh ngưỡng §13.7).
- **(b) Nâng/vá PixiJS.** Nếu đúng là `Batcher.destroy()` không huỷ buffer thì đây là lỗi thư
  viện; chờ bản vá hoặc tự patch. Không đổi hình, nhưng phụ thuộc bên ngoài và tôi chưa đọc
  hết đường đó.
- **(c) Chấp nhận và chặn trần.** 12,6 MB/giờ: một ca 2 tiếng là +25 MB. Đặt một trần cho
  tổng buffer gom lô rồi dựng lại renderer khi vượt (cơ chế §13.8 đã có sẵn). Chữa ngọn,
  nhưng rẻ và không đổi hình.

Tôi đề xuất **(a)** vì nó cắt đúng nguyên nhân mình kiểm soát được, và đo được bằng chính bộ
đếm `glBatchKB` đã có. Nếu anh muốn an toàn về hình thì **(c)** trước, **(a)** sau.
