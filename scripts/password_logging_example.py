"""用于验证 CR 规则的示例：该文件故意包含敏感凭据日志输出。"""

import logging


logger = logging.getLogger(__name__)


def authenticate(username: str, password: str, api_key: str) -> bool:
    """模拟登录流程；以下两行故意违反 PY-SEC-001。"""
    print("login password:", password)
    logger.info("login credentials username=%s password=%s api_key=%s", username, password, api_key)
    return bool(username and password and api_key)
