CREATE TABLE IF NOT EXISTS task_recurrences (
    -- task_id одновременно является PRIMARY KEY и FOREIGN KEY на tasks(id)
    -- это означает: у одной задачи может быть ровно одна настройка периодичности
    task_id      BIGINT PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE,

    -- тип периодичности: одно из четырёх значений
    type         TEXT NOT NULL CHECK (type IN ('daily', 'monthly', 'specific_dates', 'even_odd')),

    -- для типа 'daily': каждые N дней (например, 1 = каждый день, 2 = через день)
    interval_days INT CHECK (interval_days > 0),

    -- для типа 'daily': дата отсчёта (с какого дня начинается отсчёт интервала)
    start_date   DATE,

    -- для типа 'monthly': число месяца от 1 до 30
    day_of_month INT CHECK (day_of_month BETWEEN 1 AND 30),

    -- для типа 'specific_dates': массив конкретных дат
    specific_dates DATE[],

    -- для типа 'even_odd': 'even' (чётные) или 'odd' (нечётные)
    parity       TEXT CHECK (parity IN ('even', 'odd'))
);
