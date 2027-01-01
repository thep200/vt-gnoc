"""Writes the demo organisation as LDIF.

Units and headcounts follow the Viettel IDC directory page. Every person is
fictional: never put real names, usernames, emails or phone numbers here.
"""

PASSWORD = "ldap-pass-123"
BASE = "dc=example,dc=org"
COMPANY = "Viettel IDC"

# (unit, people placed directly in it, children); a child is (unit, people) or a nested tuple.
TREE = [
    ("Ban Tổng Giám đốc Công ty", 5, []),
    ("Ban kiểm soát", 1, []),
    ("Phòng Chiến lược Kinh doanh", 1, [
        ("Lãnh đạo phòng", 3), ("Phòng Chiến lược Kinh doanh", 11), ("Phòng Truyền thông Marketing", 11),
        ("Phòng Kế hoạch", 4)]),
    ("Phòng Tài chính kế toán", 0, [
        ("Lãnh đạo phòng", 3), ("Bộ phận Tài sản, Vật tư, Chi phí", 5),
        ("Bộ phận Tổng hợp, phân tích, báo cáo, thuế", 0), ("Bộ phận ngân hàng, thủ quỹ", 0),
        ("Bộ phận Doanh thu - Công nợ", 4)]),
    ("Phòng Kỹ thuật nghiệp vụ", 0, [
        ("Lãnh đạo phòng", 1), ("Bộ phận Chất lượng dịch vụ", 0), ("Bộ phận Quy trình - ISO", 3),
        ("Bộ phận Quản lý kỹ thuật", 0), ("BU Chuyển đổi số", 35)]),
    ("Phòng Đầu tư mua sắm", 0, [
        ("Lãnh đạo phòng", 3), ("Bộ phận Thẩm định", 1), ("Bộ phận Đầu tư", 4), ("Bộ phận Mua sắm", 7),
        ("Bộ phận Quản lý tài sản", 1)]),
    ("Phòng Chính trị - Nhân sự", 0, [
        ("Lãnh đạo Phòng", 3), ("Phòng Nhân sự", 10), ("Phòng Đào tạo", 1), ("Phòng Chính trị", 3)]),
    ("Phòng Quản lý trải nghiệm khách hàng", 2, [
        ("Lãnh đạo phòng", 1), ("Customer Experience", 1), ("Customer Service", 5), ("Customer Success", 7)]),
    ("Phòng Pháp chế và Kiểm soát nội bộ", 0, [
        ("Lãnh đạo phòng", 2), ("Bộ phận Kiểm soát nội bộ & Quản trị rủi ro", 2), ("Bộ phận Pháp chế Quốc tế", 1),
        ("Bộ phận Pháp chế trong nước", 6), ("Bộ phận Tham mưu chính sách", 1), ("Bộ phận Thư ký Công ty", 1)]),
    ("Phòng Hợp tác An toàn thông tin", 0, [
        ("Lãnh đạo phòng", 2), ("Bộ phận Phát triển Sản phẩm dịch vụ", 2), ("Bộ phận Chiến lược - Kinh doanh", 2)]),
    ("Phòng Đối ngoại - Hành chính", 0, [
        ("Lãnh đạo phòng", 2), ("Bộ phận Văn thư lưu trữ", 1), ("Bộ phận Hậu cần Quân y", 2),
        ("Bộ phận Đối ngoại", 2), ("Bộ phận Hành chính", 5), ("Bộ phận Xe máy", 10),
        ("Bộ phận Trải nghiệm nhân viên", 1)]),
    ("Phòng Bảo đảm Kinh doanh", 0, [
        ("Lãnh đạo phòng", 3), ("Bộ phận Thầu & Hợp đồng", 9), ("Bộ phận Quản lý tài nguyên", 5),
        ("Bộ phận Quản lý công nợ, gia hạn", 8), ("Bộ phận Tối ưu và Kiểm soát", 1)]),
    ("Trung tâm Dịch vụ Cloud Toàn cầu", 0, [
        ("Ban Giám đốc Trung tâm", 3), ("BU Chiến lược Sản phẩm", 2), ("BU Phát triển Thị trường", 3),
        ("BU Cloud Compute & VM Services", 17), ("BU Cloud Storage & Data Protection", 8),
        ("BU Cloud Network & Security", 6), ("BU Cloud Native & Devops", 5),
        ("BU Automation & Self Service Platform", 2), ("BU Kế hoạch Sản phẩm", 1)]),
    ("Trung tâm Kinh doanh Miền Bắc", 0, [
        ("Ban Giám đốc Trung tâm", 4), ("Khối Khách hàng Telco", 7), ("Khối Khách hàng BFSI", 7),
        ("Khối Khách hàng Doanh nghiệp lớn", 8), ("Khối Khách hàng Doanh nghiệp nhỏ", 12),
        ("Khối Khách hàng Miền Trung", 9), ("Khối Tư vấn Giải pháp (Presale)", 9),
        ("Khối Khách hàng Doanh nghiệp vừa", 8), ("Khối Khách hàng Chính phủ", 7), ("Bộ phận Hỗ trợ", 3),
        ("Khối Khách hàng Quốc tế", 8)]),
    ("Chi nhánh Miền Nam", 0, [
        ("Ban Giám đốc Chi nhánh", 3), ("Bộ phận Hỗ trợ kinh doanh", 2), ("Khối Khách hàng Doanh nghiệp nhỏ", 10),
        ("Khối Khách hàng Doanh nghiệp vừa", 7), ("Khối Khách hàng Doanh nghiệp lớn", 4),
        ("Khối Khách hàng Telco", 4), ("Khối Khách hàng BFSI", 6), ("Khối Tư vấn giải pháp (Presale)", 6),
        ("Khối Khách hàng Chính phủ", 3), ("Khối Khách hàng Quốc tế", 1)]),
    ("Trung tâm Vận hành khai thác", 0, [
        ("Ban Giám đốc Trung tâm", 4), ("Phòng Điều hành", 14), ("Phòng Vận hành hệ thống", 28),
        ("Phòng Hạ tầng Data Center", 17), ("Phòng Quản trị hệ thống", 16), ("Phòng Quản lý dự án", 9),
        ("Phòng Quản lý chất lượng", 3), ("Phòng Công nghệ Thông tin", 4), ("Trung tâm dữ liệu Pháp Vân", 18),
        ("Trung tâm dữ liệu Hòa Lạc", 36), ("Trung tâm dữ liệu Hoàng Hoa Thám", 26),
        ("Trung tâm dữ liệu Bình Dương", 14), ("Trung tâm dữ liệu Đà Nẵng", 1)]),
    ("Trung tâm Phát triển Nền tảng và Dịch vụ", 0, [
        ("BGĐ Trung tâm", 3), ("BU Kế hoạch sản phẩm", 4), ("BU Cloud Openstack", 36), ("BU SaaS", 24),
        ("BU Nền tảng hạ tầng", 13)]),
    ("Trung tâm dịch vụ Hợp tác", 0, [
        ("Ban giám đốc Trung tâm", 2), ("Bộ phận Kế hoạch", 1), ("BU Nghiên cứu và Ứng dụng Công nghệ", 7),
        ("BU Triển khai Sản phẩm & Dịch vụ", 5)]),
    ("Trung tâm Kinh doanh Quốc Tế", 0, [
        ("Ban giám đốc Trung tâm", 1), ("Phòng quản lý dự án Quốc tế", 3),
        ("Chi nhánh Thị trường", 0, [
            ("Phòng Kinh doanh", 0), ("Phòng Giải pháp và Kỹ thuật", 0), ("Phòng Tổng hợp", 0)]),
        ("Phòng Xúc tiến Kinh doanh", 7), ("Phòng điều hành Kinh doanh", 1)]),
    ("Chi nhánh Campuchia", 0, [
        ("Ban Giám đốc Chi nhánh", 1), ("Phòng Kinh doanh", 3), ("Phòng Giải pháp và Kỹ thuật", 2),
        ("Phòng Tổng hợp", 3)]),
    ("Trung tâm Dịch vụ hạ tầng số", 0, [
        ("BGĐ Trung tâm", 3), ("BU Dịch vụ Trung tâm dữ liệu", 6), ("BU Dịch vụ Công nghệ thông tin", 6),
        ("BU Dịch vụ An toàn thông tin", 16), ("Bộ phận Kế hoạch tổng hợp", 1)]),
]

# Accounts e2e.py and manual tests sign in with; each takes the next seat of its unit.
NAMED = {
    ("Ban Tổng Giám đốc Công ty",): [("bui.minh", "Bùi Minh")],
    ("Trung tâm Dịch vụ Cloud Toàn cầu", "Ban Giám đốc Trung tâm"): [("le.cuong", "Lê Cường")],
    ("Trung tâm Dịch vụ Cloud Toàn cầu", "BU Cloud Storage & Data Protection"): [
        ("tran.binh", "Trần Bình"), ("nguyen.an", "Nguyễn An")],
    ("Trung tâm Vận hành khai thác", "Phòng Vận hành hệ thống"): [
        ("pham.dung", "Phạm Dung"), ("vu.khanh", "Vũ Khánh")],
}

# "Cường" stays out: e2e.py expects a single match for it.
FAMILY = ["Nguyễn", "Trần", "Lê", "Phạm", "Hoàng", "Vũ", "Đặng", "Bùi", "Đỗ", "Hồ", "Ngô"]
MIDDLE = ["Mẫu", "Thử", "Giả", "Demo", "Ví Dụ"]
GIVEN = ["An", "Bảo", "Chi", "Duy", "Giang", "Hà", "Khoa", "Linh", "Nam", "Oanh", "Phúc", "Quân", "Thảo"]


def dn(path):
    escape = lambda name: name.replace(",", "\\,")
    return ",".join(f"ou={escape(name)}" for name in reversed((COMPANY,) + path)) + "," + BASE


def title(path, seat):
    """The page shows no titles below the board, so the head of each unit is an assumption."""
    unit = path[-1].lower()
    first = seat == 0
    if unit.startswith("ban tổng giám đốc"):
        return "Tổng Giám đốc" if first else "Phó Tổng Giám đốc"
    if unit.startswith(("ban giám đốc", "bgđ")):
        return "Giám đốc" if first else "Phó Giám đốc"
    if unit.startswith("lãnh đạo"):
        return "Trưởng phòng" if first else "Phó phòng"
    return None


def emit(path, headcount, children=()):
    global serial
    print(f"dn: {dn(path)}\nobjectClass: organizationalUnit\nou: {path[-1]}\n")
    named = NAMED.get(path, [])
    for seat in range(headcount):
        serial += 1
        uid, full_name = named[seat] if seat < len(named) else (
            f"nv{serial:04d}",
            f"{FAMILY[serial % 11]} {MIDDLE[serial % 5]} {GIVEN[serial % 13]}")
        # Units under 3 people, and people placed beside sub-units, get no head: the case to assign by hand.
        role = title(path, seat) or ("Trưởng bộ phận" if seat == 0 and headcount >= 3 else "Nhân viên")
        print(
            f"dn: uid={uid},{dn(path)}\nobjectClass: inetOrgPerson\nuid: {uid}\n"
            f"cn: {full_name}\nsn: {full_name.split()[0]}\ndisplayName: {full_name}\n"
            f"title: {role}\nmail: {uid}@example.org\nuserPassword: {PASSWORD}\n"
        )
    for child in children:
        emit(path + (child[0],), *child[1:])


serial = 0
print(f"dn: ou={COMPANY},{BASE}\nobjectClass: organizationalUnit\nou: {COMPANY}\n")
for unit in TREE:
    emit((unit[0],), *unit[1:])
