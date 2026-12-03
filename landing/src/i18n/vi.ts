import type zh from './zh';

const vi: typeof zh = {
  htmlLang: 'vi',
  title: 'YesPlayMusic — Toàn bộ âm nhạc của bạn, trong một trình phát tinh tế.',
  description: 'YesPlayMusic là trình phát nhạc máy tính mã nguồn mở, đa nền tảng dành cho macOS, Windows và Linux. Được thiết kế với giao diện gọn gàng và chăm chút tỉ mỉ, ứng dụng đưa thư viện nhạc cục bộ cùng các nguồn nhạc từ plugin về chung một nơi — không rườm rà, rối mắt. Dù đang thưởng thức bộ sưu tập cá nhân hay mở rộng trải nghiệm với plugin, YesPlayMusic luôn giữ trọn sự tập trung vào âm nhạc của bạn.',
  nav: { download: 'Tải xuống' },
  hero: {
    title: ['Toàn bộ âm nhạc của bạn,', 'trong một trình phát tinh tế.'],
    titlePunct: '',
    subtitle: ['Trình phát nhạc máy tính mã nguồn mở', 'cho macOS, Windows và Linux — hỗ trợ plugin.'],
    download: 'Tải miễn phí',
    local: 'Nhạc trên máy',
    morePlugins: 'Thêm plugin',
    slides: ['Thư viện', 'Trang chủ', 'Đang phát', 'Album', 'Coverflow'],
  },
  features: {
    label: 'TÍNH NĂNG',
    title: 'Không chỉ đẹp mắt, mà còn mượt mà.',
    coverflow: { title: 'Coverflow', body: 'Kéo, cuộn hoặc dùng phím mũi tên để lật xem album, danh sách phát, bài hát và nghệ sĩ. Nhấp một lần để phát.' },
    native: { title: 'Ứng dụng gốc', body: 'Viết lại hoàn toàn bằng Flutter và biên dịch thành ứng dụng gốc cho từng nền tảng, không phải trình duyệt bọc web.', builtWith: 'Built with' },
    shelf: { title: 'Kệ đĩa nhạc', body: 'Các album xếp ngay ngắn như gáy đĩa trên kệ, sắp xếp theo ngày phát hành.' },
    local: { title: 'Nhạc trên máy', body: 'Quét thư mục, đọc thẻ siêu dữ liệu và ảnh bìa nhúng sẵn.' },
    media: { title: 'Phím media và trung tâm điều khiển', body: 'Tạm dừng hoặc chuyển bài mọi lúc mà không cần quay lại cửa sổ ứng dụng.', chips: ['Phím media', 'Nút tai nghe', 'Màn hình khóa'] },
    ai: {
      title: 'Để trợ lý AI điều khiển trình phát',
      body: 'Tích hợp sẵn MCP Server giúp AI Agent của bạn tìm bài hát, phát nhạc, quản lý hàng đợi và danh sách phát.',
      hint: 'Bật trong Cài đặt → MCP',
      ask: 'Mở chút nhạc nhẹ nhàng để viết code, đừng ồn quá nhé',
      reply: 'Đang phát "Tập Trung Thuần Khiết", còn 11 bài tiếp theo trong hàng đợi.',
      playlist: 'Tập Trung Thuần Khiết',
      playing: 'Đang phát',
    },
    open: { title: 'Miễn phí và mã nguồn mở', body: 'Giấy phép GPL-3.0. Toàn bộ mã nguồn có trên GitHub.' },
  },
  plugins: {
    label: 'PLUGIN',
    title: 'Kết nối kho nhạc của riêng bạn',
    body: 'Trình phát không tích hợp sẵn bất kỳ dịch vụ nhạc trực tuyến nào. Cài thêm một plugin là có thêm một nguồn nhạc cho Trang chủ, Tìm kiếm, album và danh sách phát.',
    official: 'Plugin chính thức',
    browse: {
      label: 'DÀNH CHO NGƯỜI NGHE',
      title: 'Khám phá plugin',
      body: 'Plugin chính thức có thể cài bằng một cú nhấp ngay trong ứng dụng. Plugin cộng đồng được đăng trên GitHub với thẻ yesplaymusic-plugin.',
      steps: ['Mở Cài đặt → Plugin → Cài đặt plugin', 'Dán liên kết kho GitHub, Release hoặc tệp .zip', 'Chọn nguồn đó trong mục Nguồn nhạc ngay tại màn hình cài đặt'],
      cta: 'Khám phá trên GitHub',
    },
    develop: {
      label: 'DÀNH CHO NHÀ PHÁT TRIỂN',
      title: 'Phát triển plugin',
      body: 'Một plugin chỉ gồm tệp plugin.json và một mô-đun JavaScript. Xuất hàm nào, ứng dụng hiển thị ngay tính năng đó.',
      cta: 'Đọc hướng dẫn phát triển plugin',
    },
    safety: [
      ['Chạy cách ly an toàn', 'Mỗi plugin chạy trong hộp cát riêng, không thể chạm tới tệp trên máy hay tự ý chạy chương trình khác.'],
      ['Chỉ truy cập trang web đã khai báo', 'Plugin chỉ được kết nối tới những trang web ghi rõ trong tệp kê khai của nó.'],
      ['Cần cấp phép khi chạy chương trình cục bộ', 'Muốn khởi chạy chương trình trên máy, plugin phải khai báo trước và được bạn cho phép riêng trong Cài đặt.'],
    ],
  },
  more: {
    label: 'SẢN PHẨM KHÁC',
    title: 'Các dự án khác của tôi',
    products: [
      { name: 'Tên sản phẩm', body: 'Một câu giới thiệu sản phẩm làm gì và dành cho ai', href: '#' },
      { name: 'Tên sản phẩm', body: 'Một câu giới thiệu sản phẩm làm gì và dành cho ai', href: '#' },
      { name: 'Tên sản phẩm', body: 'Một câu giới thiệu sản phẩm làm gì và dành cho ai', href: '#' },
    ],
  },
  download: {
    label: 'TẢI VỀ',
    title: 'Chọn nền tảng của bạn',
    installVia: 'Hoặc cài qua {tool}',
    platforms: [
      { os: 'macOS', detail: 'macOS 12+', assets: [{ label: 'Apple Silicon', url: '/download/macos.dmg' }, { label: 'Intel', url: '/download/macos-x64.dmg' }], installCmd: 'brew install --cask yesplaymusic' },
      { os: 'Windows', detail: 'Windows 10 / 11', assets: [{ label: 'x64', url: '/download/windows-x64-setup.exe' }, { label: 'ARM64', url: '/download/windows-arm64-setup.exe' }], note: 'Bộ cài chưa có chữ ký số; nếu SmartScreen cảnh báo, hãy bấm “More info → Run anyway”.', installCmd: 'winget install qier222.YesPlayMusic' },
      { os: 'Linux', detail: 'x64 / arm64', assets: [{ label: 'x64', url: '/download/linux-x64.tar.gz' }, { label: 'ARM64', url: '/download/linux-arm64.tar.gz' }], noteBefore: 'Cần libmpv2. Cài bằng trình quản lý gói của bản phân phối, ví dụ:', noteCmd: 'sudo apt install libmpv2', noteAfter: 'Trên các bản phân phối cũ, gói có tên libmpv1.', installCmd: 'flatpak install flathub io.github.qier222.YesPlayMusic' },
    ],
  },
  footer: { license: 'Mã nguồn mở theo giấy phép GPL-3.0', links: ['GitHub', 'Hướng dẫn plugin', 'Nhật ký cập nhật', 'Báo lỗi'] },
};
export default vi;
