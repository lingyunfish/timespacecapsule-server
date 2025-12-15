-- 时空记忆胶囊数据库初始化脚本

-- 创建数据库（如果不存在）
CREATE DATABASE IF NOT EXISTS timespacecapsule CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE timespacecapsule;

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(36) PRIMARY KEY,
    open_id VARCHAR(100) UNIQUE NOT NULL,
    nick_name VARCHAR(100) DEFAULT '',
    avatar_url VARCHAR(500) DEFAULT '',
    gender TINYINT DEFAULT 0,
    city VARCHAR(50) DEFAULT '',
    province VARCHAR(50) DEFAULT '',
    country VARCHAR(50) DEFAULT '',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_open_id (open_id),
    INDEX idx_deleted_at (deleted_at)
);

-- 用户统计表
CREATE TABLE IF NOT EXISTS user_stats (
    user_id VARCHAR(36) PRIMARY KEY,
    publish_count INT DEFAULT 0,
    like_count INT DEFAULT 0,
    visit_count INT DEFAULT 0,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- 地点表
CREATE TABLE IF NOT EXISTS locations (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    address VARCHAR(500) DEFAULT '',
    latitude DECIMAL(10,8) NOT NULL,
    longitude DECIMAL(11,8) NOT NULL,
    photo_count INT DEFAULT 0,
    description TEXT,
    cover_image VARCHAR(500) DEFAULT '',
    created_by VARCHAR(36),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_lat_lng (latitude, longitude),
    INDEX idx_name (name),
    INDEX idx_created_by (created_by),
    INDEX idx_deleted_at (deleted_at),
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
);

-- 记忆表
CREATE TABLE IF NOT EXISTS memories (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    location_id VARCHAR(36),
    image_url VARCHAR(500) NOT NULL,
    thumbnail VARCHAR(500) DEFAULT '',
    description TEXT,
    latitude DECIMAL(10,8) NOT NULL,
    longitude DECIMAL(11,8) NOT NULL,
    location_name VARCHAR(200) DEFAULT '',
    location_address VARCHAR(500) DEFAULT '',
    privacy_level VARCHAR(20) DEFAULT 'public',
    like_count INT DEFAULT 0,
    comment_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_user_id (user_id),
    INDEX idx_location_id (location_id),
    INDEX idx_created_at (created_at),
    INDEX idx_lat_lng (latitude, longitude),
    INDEX idx_privacy_level (privacy_level),
    INDEX idx_deleted_at (deleted_at),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (location_id) REFERENCES locations(id) ON DELETE SET NULL
);

-- 记忆点赞表
CREATE TABLE IF NOT EXISTS memory_likes (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    memory_id VARCHAR(36) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_user_memory (user_id, memory_id),
    INDEX idx_user_id (user_id),
    INDEX idx_memory_id (memory_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (memory_id) REFERENCES memories(id) ON DELETE CASCADE
);

-- 评论表
CREATE TABLE IF NOT EXISTS comments (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    memory_id VARCHAR(36) NOT NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_user_id (user_id),
    INDEX idx_memory_id (memory_id),
    INDEX idx_created_at (created_at),
    INDEX idx_deleted_at (deleted_at),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (memory_id) REFERENCES memories(id) ON DELETE CASCADE
);

-- 插入一些测试数据
INSERT IGNORE INTO users (id, open_id, nick_name, avatar_url, gender, city, province, country) VALUES
('test-user-1', 'test_openid_1', '测试用户1', 'https://example.com/avatar1.jpg', 1, '北京', '北京', '中国'),
('test-user-2', 'test_openid_2', '测试用户2', 'https://example.com/avatar2.jpg', 2, '上海', '上海', '中国');

INSERT IGNORE INTO user_stats (user_id, publish_count, like_count, visit_count) VALUES
('test-user-1', 5, 20, 3),
('test-user-2', 3, 15, 2);

INSERT IGNORE INTO locations (id, name, address, latitude, longitude, photo_count, description, created_by) VALUES
('test-location-1', '天安门广场', '北京市东城区天安门广场', 39.9042, 116.4074, 10, '中华人民共和国的象征', 'test-user-1'),
('test-location-2', '外滩', '上海市黄浦区外滩', 31.2304, 121.4737, 8, '上海的标志性景点', 'test-user-2');

INSERT IGNORE INTO memories (id, user_id, location_id, image_url, thumbnail, description, latitude, longitude, location_name, location_address, privacy_level, like_count, comment_count) VALUES
('test-memory-1', 'test-user-1', 'test-location-1', 'https://example.com/memory1.jpg', 'https://example.com/thumb1.jpg', '在天安门广场的美好回忆', 39.9042, 116.4074, '天安门广场', '北京市东城区天安门广场', 'public', 5, 2),
('test-memory-2', 'test-user-2', 'test-location-2', 'https://example.com/memory2.jpg', 'https://example.com/thumb2.jpg', '外滩夜景真美', 31.2304, 121.4737, '外滩', '上海市黄浦区外滩', 'public', 3, 1);

INSERT IGNORE INTO comments (id, user_id, memory_id, content) VALUES
('test-comment-1', 'test-user-2', 'test-memory-1', '真是太美了！'),
('test-comment-2', 'test-user-1', 'test-memory-2', '上海的夜景确实很棒');

INSERT IGNORE INTO memory_likes (id, user_id, memory_id) VALUES
('test-like-1', 'test-user-2', 'test-memory-1'),
('test-like-2', 'test-user-1', 'test-memory-2');