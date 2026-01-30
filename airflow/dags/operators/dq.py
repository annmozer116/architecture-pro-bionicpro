from airflow.models import BaseOperator
from airflow.providers.clickhouse.hooks.clickhouse import ClickHouseHook
from airflow.providers.postgres.hooks.postgres import PostgresHook
from airflow.utils.decorators import apply_defaults
import logging

class DataQualityOperator(BaseOperator):
    """
    Оператор проверки качества данных
    """
    
    @apply_defaults
    def __init__(
        self,
        postgres_conn_id=None,
        clickhouse_conn_id=None,
        quality_checks=None,
        *args, **kwargs
    ):
        super().__init__(*args, **kwargs)
        self.postgres_conn_id = postgres_conn_id
        self.clickhouse_conn_id = clickhouse_conn_id
        self.quality_checks = quality_checks or []
        
    def execute(self, context):
        self.log.info("Запуск проверки качества данных")
        
        failing_tests = []
        
        for check in self.quality_checks:
            check_name = check.get('name', 'Unnamed check')
            check_type = check.get('type', 'postgres')
            sql = check.get('sql')
            expected_result = check.get('expected_result')
            
            self.log.info(f"Выполняем проверку: {check_name}")
            
            try:
                if check_type == 'postgres' and self.postgres_conn_id:
                    hook = PostgresHook(postgres_conn_id=self.postgres_conn_id)
                elif check_type == 'clickhouse' and self.clickhouse_conn_id:
                    hook = ClickHouseHook(clickhouse_conn_id=self.clickhouse_conn_id)
                else:
                    raise ValueError(f"Неизвестный тип проверки: {check_type}")
                
                result = hook.get_first(sql)
                
                if expected_result is not None and result != expected_result:
                    failing_tests.append({
                        'name': check_name,
                        'expected': expected_result,
                        'actual': result
                    })
                    self.log.error(f"Проверка провалена: {check_name}")
                else:
                    self.log.info(f"Проверка пройдена: {check_name}")
                    
            except Exception as e:
                self.log.error(f"Ошибка при выполнении проверки {check_name}: {str(e)}")
                raise
        
        if failing_tests:
            error_msg = f"Провалены проверки качества данных:\n"
            for test in failing_tests:
                error_msg += f"- {test['name']}: ожидалось {test['expected']}, получено {test['actual']}\n"
            raise ValueError(error_msg)
        
        self.log.info("Все проверки качества данных пройдены успешно")