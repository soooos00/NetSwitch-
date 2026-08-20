#!/usr/bin/env python3
"""构建 NetSwitch 的 OpenWrt ipk 安装包。

注意:此固件(Kwrt)的 opkg 变体用 deb_extract,把 ipk 当作
外层 gzip tar 处理(内含 control.tar.gz 和 data.tar.gz 两个成员),
而非标准的 ar 归档。因此这里用 gzip tar 格式构建。
"""
import io
import os
import tarfile
import time

PKG = 'netswitch'
VERSION = '1.0.0'
ARCH = 'aarch64_cortex-a53'

BASE = os.path.dirname(os.path.abspath(__file__))
DATA_DIR = os.path.join(BASE, 'data')

# 需要可执行权限的文件
DATA_MODES = {
    'usr/bin/netswitch': 0o755,
    'etc/init.d/netswitch': 0o755,
}


def read(p):
    with open(p, 'rb') as f:
        return f.read()


def build_tar(members):
    """members: [(tar内路径, 内容bytes, 权限mode)], 生成 gzip tar。"""
    buf = io.BytesIO()
    with tarfile.open(fileobj=buf, mode='w:gz', format=tarfile.GNU_FORMAT) as tf:
        for name, content, mode in members:
            ti = tarfile.TarInfo(name)
            ti.size = len(content)
            ti.mode = mode
            ti.uid = 0
            ti.gid = 0
            ti.mtime = int(time.time())
            tf.addfile(ti, io.BytesIO(content))
    return buf.getvalue()


def main():
    # 内层 control.tar.gz: control + postinst
    control_gz = build_tar([
        ('control', read(os.path.join(BASE, 'control')), 0o644),
        ('postinst', read(os.path.join(BASE, 'postinst')), 0o755),
    ])

    # 内层 data.tar.gz: 打包 data/ 下所有文件
    data_members = []
    for root, dirs, files in os.walk(DATA_DIR):
        for fn in files:
            full = os.path.join(root, fn)
            rel = os.path.relpath(full, DATA_DIR).replace(os.sep, '/')
            mode = DATA_MODES.get(rel, 0o644)
            data_members.append((rel, read(full), mode))
    data_gz = build_tar(data_members)

    # 外层: gzip tar,包含 control.tar.gz 和 data.tar.gz 两个成员
    outer = io.BytesIO()
    with tarfile.open(fileobj=outer, mode='w:gz', format=tarfile.GNU_FORMAT) as tf:
        for name, content in [('control.tar.gz', control_gz),
                              ('data.tar.gz', data_gz)]:
            ti = tarfile.TarInfo(name)
            ti.size = len(content)
            ti.mode = 0o644
            ti.uid = 0
            ti.gid = 0
            ti.mtime = int(time.time())
            tf.addfile(ti, io.BytesIO(content))

    out = os.path.join(BASE, '%s_%s_%s.ipk' % (PKG, VERSION, ARCH))
    with open(out, 'wb') as f:
        f.write(outer.getvalue())
    print('built: %s (%d bytes)' % (out, len(outer.getvalue())))


if __name__ == '__main__':
    main()
