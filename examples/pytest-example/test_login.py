import time
import random
import uuid
import requests
from datetime import datetime

def test_login_flaky():
    """Example of a flaky pytest test with multiple issues"""
    
    # Flaky pattern #1: Hard-coded sleep
    time.sleep(0.5)
    
    # Flaky pattern #2: Unmocked API call
    response = requests.post('https://api.example.com/login', json={
        'username': 'test',
        'password': 'test'
    })
    
    # Flaky pattern #3: Non-deterministic random data
    session_id = uuid.uuid4()
    random_value = random.randint(1, 100)
    
    # Flaky pattern #4: Time-dependent code without mocking
    timestamp = datetime.now()
    
    # Flaky pattern #5: Race condition - not using proper async/await
    # (simulated with quick operations)
    data = response.json()
    
    assert data['success'] == True
    assert timestamp is not None


class TestAuthFlaky:
    """Test class with flaky tests"""
    
    def test_authentication_race(self):
        """Test with race condition"""
        # Shared state issue
        global auth_token
        auth_token = "temp_token"
        
        # Time-based check without mocking
        start_time = time.time()
        time.sleep(0.1)
        elapsed = time.time() - start_time
        
        assert elapsed < 0.2  # Flaky timing assertion
        assert auth_token == "temp_token"
    
    def test_database_without_cleanup(self):
        """Test with database operations but no rollback"""
        # Simulated database operation
        # In real scenario: db.session.add(user)
        # Missing: db.session.rollback()
        
        assert True  # Placeholder


def test_file_operations_without_tmpdir():
    """Test with file operations not using pytest fixtures"""
    # Flaky: writes to real filesystem instead of tmp_path
    with open('/tmp/test_file.txt', 'w') as f:
        f.write('test data')
    
    # This can fail if file already exists or permissions issue
    assert True


def test_async_sleep_issue():
    """Test with asyncio sleep pattern"""
    import asyncio
    
    async def slow_operation():
        await asyncio.sleep(0.5)
        return "done"
    
    # Potential flakiness: timing assumptions
    result = asyncio.run(slow_operation())
    assert result == "done"

