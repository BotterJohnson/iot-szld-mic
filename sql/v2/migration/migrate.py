"""仅在本项目本机 Compose 中将已核对的旧快照复制到空的 V2 库。"""
import argparse
import os
from pathlib import Path
import re
import subprocess
import sys
import time

HERE = Path(__file__).resolve().parent
COMPOSE = ['docker', 'compose', '-f', str(HERE.parents[2]/'docker/compose.yaml'),
           'exec', '-T', 'postgres', 'sh', '-ec']
TARGET = 'iot_szld_v2'
# 仅传送明确使用的列，源端不读取密码、令牌、原始请求、密钥和私有配置。
FIELDS = """
identity.admin id username nickname mobile email created_at updated_at
identity.mini_user id role_id mobile nickname verified_at created_at updated_at
identity.role_group id name created_at updated_at
identity.admin_role id role_id admin_id
identity.mini_field_rule id role_id field can_read can_write
device.device id macno sn name dev_type hardware_dev_type lang mac at_det iccid status created_at updated_at deleted_at is_brain is_dynamic is_health is_prescription is_wifi_config
device.device_snapshot id device_id version last_reported_at run_status device_mode device_hz duration_seconds light sound
device.device_upgrade_setting id device_id upgrade_mode
device.firmware id device_type new_version description download_path created_at updated_at
device.device_location_policy id version mode max_interval_days month_limit created_at
device.device_location_task id device_id request_id trigger_type policy_version admin_id created_at sent_at finished_at result status history_id parent_task_id
device.device_location_history id device_id source lng lat radius_m province city district address changed_at
device.device_location device_id history_id located_at
platform.attachment id legacy_path filename filesize mimetype uploaded_at
platform.system_config id name title value
rhythm.rhythm_version id version name created_at updated_at
rhythm.rhythm_type id version_id name name_en icon sort created_at updated_at status deleted_at
rhythm.rhythm_function id version_id pid name name_en icon background sort created_at updated_at status deleted_at
rhythm.rhythm_param id version_id func_id name name_en rate duration sort created_at updated_at status deleted_at rate_cycle prescription_data
rhythm.device_mode id name name_en images gif color device_mode rate duration created_at deleted_at
rhythm.device_prescription id name name_en images gif color device_mode rate duration created_at deleted_at type pid
integration.api_category id code name
integration.api_provider id code name category created_at updated_at
integration.api_credential id provider_id name is_default
integration.api_llm_model id provider_id credential_id model_code temperature max_tokens created_at updated_at
integration.api_voice_capability id provider_id capability token_ttl_seconds refresh_ahead_seconds created_at updated_at
integration.api_key_request_log id request_id app_version result created_at
"""

# 只允许 Docker 本地引擎。错误仅输出首行，不在终端泄露行数据或重复键值。
def run(args, data=b''):
    p = subprocess.run(args, input=data, capture_output=True)
    if p.returncode:
        msg = p.stderr.decode('utf8', 'replace').splitlines()
        raise SystemExit(next((x.split('DETAIL:')[0] for x in msg if 'ERROR:' in x), '本地数据库命令失败'))
    return p.stdout

# 强制源库只读，统一时间和编码，COPY 文本不写磁盘。
def sql(db, data):
    flag = 'PGOPTIONS="-c default_transaction_read_only=on" ' if db == 'iot_szld' else ''
    return run(COMPOSE+[flag+'PGCLIENTENCODING=UTF8 psql -XqAt -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d '+db], data)

# 同一只读快照内按列白名单导出，用 COPY 转义数据，临时表随目标事务结束销毁。
def snapshot():
    commands = ['BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;', "SET LOCAL timezone='UTC';"]
    for line in FIELDS.strip().splitlines():
        table, *cols = line.split()
        dest = 'old_'+table.split('.')[1]
        fields = ','.join(cols)
        where = " WHERE category='basic' AND name IN ('name','beian','site_logo')" if table=='platform.system_config' else ''
        commands.append(f"""SELECT 'CREATE TEMP TABLE {dest} ('||
          string_agg(quote_ident(attname)||' '||format_type(atttypid,atttypmod),',' ORDER BY attnum)||');'
          FROM pg_attribute WHERE attrelid='{table}'::regclass AND attname=ANY(string_to_array('{fields}',','));
SELECT 'COPY {dest} ({fields}) FROM STDIN;';
COPY (SELECT {fields} FROM {table}{where}) TO STDOUT;
SELECT chr(92)||'.';""")
    return sql('iot_szld', ('\n'.join(commands)+'\nCOMMIT;\n').encode())

# 候选行按目标列类型转换。仅补缺失主键，同 ID 任一迁移字段不同则整批回滚。
def mapped():
    parts = (HERE/'mapping.sql').read_text('utf8').split('-- @')
    out = [parts[0]]
    for part in parts[1:]:
        header, query = part.strip().split('\n',1)
        table, fields = header.split()
        assert re.fullmatch(r'\w+\.\w+',table) and re.fullmatch(r'id(,\w+)+',fields)
        dest = 'candidate_'+table.split('.')[1]
        left = ','.join('t.'+c for c in fields.split(','))
        out.append(f"""CREATE TEMP TABLE {dest} AS SELECT {fields} FROM {table} WITH NO DATA;
INSERT INTO {dest} {query}
WITH added AS (
 INSERT INTO {table} ({fields}) SELECT c.* FROM {dest} c
 WHERE NOT EXISTS (SELECT FROM {table} t WHERE t.id=c.id) RETURNING id
) SELECT '{table}',(SELECT count(*) FROM {dest}),count(*) FROM added;
DO $check$ BEGIN
 IF EXISTS (SELECT * FROM {dest} EXCEPT SELECT {left} FROM {table} t)
 THEN RAISE EXCEPTION '目标数据冲突 {table}'; END IF;
END $check$;""")
    out.append("""DO $payload$
    BEGIN
        IF EXISTS (SELECT FROM levels l LEFT JOIN rhythm.level_payload p ON p.level_id=l.id
           WHERE p.total_minutes IS DISTINCT FROM l.duration
              OR (nullif(l.prescription_data,'') IS NOT NULL AND
                  substring(upper(l.prescription_data) FROM 3) IS DISTINCT FROM substring(p.payload_hex FROM 3)))
        THEN RAISE EXCEPTION '旧处方的阶段内容或总时长不符'; END IF;
    END $payload$;""")
    return '\n'.join(out)

# 备份只放当前用户本地目录，用 pg_restore 核对目录可读，绝不自动覆盖目标。
def backup():
    folder = Path(os.environ['LOCALAPPDATA'])/'iot-szld-mic'/'backups'
    folder.mkdir(parents=True, exist_ok=True)
    path = folder/('v2-'+time.strftime('%Y%m%d-%H%M%S')+'.dump')
    data = run(COMPOSE+['pg_dump -Fc -U "$POSTGRES_USER" -d '+TARGET])
    with path.open('xb') as f:
        f.write(data)
    if b'TABLE DATA device device ' not in run(COMPOSE+['pg_restore -l'], path.read_bytes()):
        raise SystemExit('无法验证备份')
    print('备份', path, flush=True)

# 默认只演练。正式执行使用同一份内存快照再次演练，任何错误均由连接关闭回滚。
def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--commit', action='store_true')
    parser.add_argument('--backup', action='store_true')
    args = parser.parse_args()
    host = os.getenv('DOCKER_HOST') or run(['docker','context','inspect','--format','{{.Endpoints.docker.Host}}']).decode().strip()
    if not host.startswith(('npipe:////./pipe/', 'unix:///var/run/docker.sock')):
        sys.exit('只允许本地 Docker')
    if args.commit or args.backup:
        backup()
    prefix = b"BEGIN ISOLATION LEVEL SERIALIZABLE;\nSET LOCAL lock_timeout='5s';\nSET LOCAL timezone='UTC';\n"
    checks = (HERE/'verify.sql').read_bytes()
    body = prefix+snapshot()+mapped().encode()+b'\nSET CONSTRAINTS ALL IMMEDIATE;\n'+checks+b'\n'
    trial = sql(TARGET,body+b'ROLLBACK;\n')
    print('表 | 候选 | 新增（已回滚）\n'+trial.decode(),flush=True)
    if args.commit:
        report = sql(TARGET,body+b'COMMIT;\n')
        print('已提交\n'+report.decode(),flush=True)
        sql(TARGET,b'BEGIN READ ONLY;\n'+checks+b'\nROLLBACK;\n')
        print('重连验收通过')

if __name__ == '__main__':
    main()
