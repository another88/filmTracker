#!/bin/bash

# StreamWait - скрипт запуска приложения
# Проверяет, запущено ли приложение, и если нет - запускает его

set -e

# Цвета для вывода
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # Без цвета

# Конфигурация
PORT=${PORT:-3000}
PID_FILE=".streamwait.pid"
LOG_FILE=".streamwait.log"
HOST=${HOST:-"localhost"}

# Функция для вывода цветных сообщений
log_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

log_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

log_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

log_error() {
    echo -e "${RED}❌ $1${NC}"
}

# Проверка, запущен ли процесс по PID файлу
check_pid_file() {
    if [ -f "$PID_FILE" ]; then
        PID=$(cat "$PID_FILE")
        if ps -p "$PID" > /dev/null 2>&1; then
            echo "$PID"
            return 0
        else
            # Процесс не найден, удаляем stale PID файл
            rm -f "$PID_FILE"
        fi
    fi
    return 1
}

# Проверка, занят ли порт
check_port() {
    if command -v lsof > /dev/null 2>&1; then
        lsof -i :"$PORT" -t 2>/dev/null | head -1
    elif command -v netstat > /dev/null 2>&1; then
        netstat -tlnp 2>/dev/null | grep ":$PORT " | awk '{print $7}' | cut -d'/' -f1 | head -1
    elif command -v ss > /dev/null 2>&1; then
        ss -tlnp 2>/dev/null | grep ":$PORT " | awk '{print $6}' | cut -d',' -f2 | cut -d'=' -f2 | head -1
    else
        # Пробуем через /proc
        for pid in /proc/[0-9]*; do
            if [ -d "$pid/fd" ]; then
                if ls -l "$pid/fd" 2>/dev/null | grep -q "socket.*:$PORT"; then
                    basename "$pid"
                    return
                fi
            fi
        done
    fi
}

# Проверка, запущено ли приложение
is_running() {
    # Сначала проверяем PID файл
    if check_pid_file > /dev/null 2>&1; then
        return 0
    fi
    
    # Затем проверяем порт
    if [ -n "$(check_port)" ]; then
        return 0
    fi
    
    return 1
}

# Запуск приложения
start_app() {
    log_info "Запуск StreamWait..."
    
    # Проверяем, существует ли бинарник
    if [ ! -f "./main" ]; then
        log_info "Компиляция приложения..."
        go build -o main ./cmd/server/main.go
    fi
    
    # Проверяем, существует ли .env
    if [ ! -f ".env" ]; then
        if [ -f ".env.example" ]; then
            log_warning "Файл .env не найден. Копируем .env.example..."
            cp .env.example .env
            log_warning "Не забудьте настроить .env перед запуском!"
        else
            log_error "Файл .env не найден!"
            exit 1
        fi
    fi
    
    # Запускаем приложение в фоне
    nohup ./main > "$LOG_FILE" 2>&1 &
    PID=$!
    
    # Сохраняем PID
    echo "$PID" > "$PID_FILE"
    
    # Ждем немного и проверяем, запустилось ли приложение
    sleep 2
    
    if ps -p "$PID" > /dev/null 2>&1; then
        log_success "Приложение запущено!"
        log_info "PID: $PID"
        log_info "Лог: $LOG_FILE"
        echo ""
        log_info "Откройте в браузере: ${GREEN}http://${HOST}:${PORT}${NC}"
    else
        log_error "Не удалось запустить приложение. Проверьте лог: $LOG_FILE"
        rm -f "$PID_FILE"
        exit 1
    fi
}

# Остановка приложения
stop_app() {
    log_info "Остановка StreamWait..."
    
    # Останавливаем по PID файлу
    if [ -f "$PID_FILE" ]; then
        PID=$(cat "$PID_FILE")
        if ps -p "$PID" > /dev/null 2>&1; then
            kill "$PID" 2>/dev/null || true
            sleep 1
            # Если процесс все еще жив, используем kill -9
            if ps -p "$PID" > /dev/null 2>&1; then
                kill -9 "$PID" 2>/dev/null || true
            fi
            log_success "Приложение остановлено (PID: $PID)"
        fi
        rm -f "$PID_FILE"
    fi
    
    # Или ищем по порту
    PORT_PID=$(check_port)
    if [ -n "$PORT_PID" ]; then
        kill "$PORT_PID" 2>/dev/null || true
        sleep 1
        if ps -p "$PORT_PID" > /dev/null 2>&1; then
            kill -9 "$PORT_PID" 2>/dev/null || true
        fi
        log_success "Приложение остановлено (порт $PORT, PID: $PORT_PID)"
    fi
    
    log_success "Готово!"
}

# Перезапуск приложения
restart_app() {
    stop_app
    sleep 1
    start_app
}

# Статус приложения
show_status() {
    if is_running; then
        PID=$(check_pid_file 2>/dev/null || check_port)
        log_success "Приложение запущено"
        if [ -n "$PID" ]; then
            log_info "PID: $PID"
        fi
        log_info "Адрес: ${GREEN}http://${HOST}:${PORT}${NC}"
        echo ""
        log_info "Для остановки: $0 stop"
        log_info "Для перезапуска: $0 restart"
    else
        log_warning "Приложение не запущено"
        echo ""
        log_info "Для запуска: $0 start"
    fi
}

# Основная логика
case "${1:-status}" in
    start)
        if is_running; then
            PID=$(check_pid_file 2>/dev/null || check_port)
            log_warning "Приложение уже запущено!"
            if [ -n "$PID" ]; then
                log_info "PID: $PID"
            fi
            log_info "Адрес: ${GREEN}http://${HOST}:${PORT}${NC}"
        else
            start_app
        fi
        ;;
    stop)
        stop_app
        ;;
    restart)
        restart_app
        ;;
    status)
        show_status
        ;;
    *)
        echo "Использование: $0 {start|stop|restart|status}"
        echo ""
        echo "Команды:"
        echo "  start   - Запустить приложение (или показать адрес, если уже запущено)"
        echo "  stop    - Остановить приложение"
        echo "  restart - Перезапустить приложение"
        echo "  status  - Показать статус приложения"
        echo ""
        echo "Переменные окружения:"
        echo "  PORT  - Порт приложения (по умолчанию: 3000)"
        echo "  HOST  - Хост приложения (по умолчанию: localhost)"
        exit 1
        ;;
esac
