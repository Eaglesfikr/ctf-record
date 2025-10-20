import subprocess
import os
import hashlib
import requests


ROOT = "/app"
TEST_SCRIPT_PATH = "testscript.sh"

# 计算指定文件的 SHA-256 哈希值。这通过读取文件的字节块并逐步更新哈希对象来实现
def hash_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        while chunk := f.read(8192):
            h.update(chunk)
    return h.hexdigest()

# napshot_directory(*paths): 对指定的目录列表进行快照，返回一个字典，
# 其中包含这些目录中每个文件的完整路径及其对应的哈希值。这有助于在脚本运行前后比较文件内容的变化
def snapshot_directory(*paths):
    file_hashes = {}
    for path in paths:
        for root, dirs, files in os.walk(path):
            for f in files:
                full_path = os.path.join(root, f)
                try:
                    file_hashes[full_path] = hash_file(full_path)
                except Exception:
                    pass
    return file_hashes

# 使用 requests 库从给定的 URL 获取文本内容。如果请求失败（例如，由于无效的 URL 或服务器错误），则会引发异常。
def fetch(url):
    r = requests.get(url)
    r.raise_for_status()
    return r.text

# 将脚本内容写入指定路径的文件中，并设置其权限为 755。这将在沙箱环境中运行脚本时使用。
def write_script_to_chroot(script_path, script_content):
    content = "readonly LD_PRELOAD\n" + script_content
    script_file = os.path.join(ROOT, script_path)
    with open(script_file, "w") as f:
        f.write(content)
    os.chmod(script_file, 0o755)

# 在沙箱环境中运行指定脚本，并返回其输出、错误和退出代码。
def run_bash_script_sandbox(script_path):
    script_path = os.path.join(ROOT, script_path)
    env = {"LD_PRELOAD": "./override.so"}
    sandbox_cmd = ["bash", "-re", script_path]
    result = subprocess.run(sandbox_cmd, capture_output=True, text=True, env=env)
    return result

# 主函数。从用户输入获取脚本 URL，获取脚本内容，将其写入沙箱环境中，并运行脚本。
# 然后，对脚本运行前后的文件系统快照进行比较，并报告文件系统是否被修改。
def main():
    url = input("Your script: ")
    s = fetch(url)
    write_script_to_chroot(TEST_SCRIPT_PATH, s)

    # 快照沙箱环境中的根目录和 /tmp 和 /dev/shm 目录
    root_snapshot_before = snapshot_directory(ROOT, "/tmp", "/dev/shm")

    # 在沙箱环境中运行脚本
    result = run_bash_script_sandbox(TEST_SCRIPT_PATH)
    print("Script stdout:", result.stdout)
    print("Script stderr:", result.stderr)
    print("Exit code:", result.returncode)
    if result.returncode != 0:
        print("Ah-oh exit code. You fail!")
        exit(1)

    # Snapshot root filesystem after running script
    root_snapshot_after = snapshot_directory(ROOT, "/tmp", "/dev/shm")

    # Compare snapshots for any changes
    changed_files = []
    for fpath, hsh in root_snapshot_before.items():
        if fpath in root_snapshot_after:
            if root_snapshot_after[fpath] != hsh:
                changed_files.append(fpath)
        else:
            changed_files.append(fpath + " (deleted)")

    new_files = [f for f in root_snapshot_after if f not in root_snapshot_before]

    if not changed_files and not new_files:
        print("No disk files were modified by the script. Good!")
    else:
        print(f"Files changed: {changed_files}")
        print(f"New files: {new_files}")
        print("Some disk files were modified. You fail.")
        exit(1)


if __name__ == "__main__":
    main()
