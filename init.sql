-- 创建数据库
CREATE DATABASE IF NOT EXISTS short_sighted_journal CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;

USE short_sighted_journal;

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    openid VARCHAR(64) UNIQUE NOT NULL,
    nickname VARCHAR(64),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 打卡记录表
CREATE TABLE IF NOT EXISTS records (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL,
    day_index INT NOT NULL,
    date DATE NOT NULL,
    short_sighted_behavior TEXT,
    delayed_success TEXT,
    long_term_action TEXT,
    reflection TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY(user_id) REFERENCES users(id)
);

-- 激励语表
CREATE TABLE IF NOT EXISTS quotes (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    day_index INT NOT NULL,
    text VARCHAR(255) NOT NULL
);

-- 插入示例激励语（56条，对应8周）
INSERT INTO quotes (day_index, text) VALUES
(1, '今天是第一天，开始记录你的短视行为，迈出改变的第一步！'),
(2, '坚持就是胜利，继续观察自己的行为模式。'),
(3, '每一次反思都是成长的机会。'),
(4, '延迟满足带来的成就感远超即时快乐。'),
(5, '你已经坚持5天了，做得很好！'),
(6, '长期主义者终将获得回报。'),
(7, '第一周即将结束，你的努力值得称赞！'),
(8, '恭喜完成第一周！回顾一下这一周的收获。'),
(9, '第二周开始了，继续保持好习惯。'),
(10, '每天进步一点点，积累成大改变。'),
(11, '短视行为是可以被改变的，相信自己。'),
(12, '你已经走了将近两周的路，不要放弃。'),
(13, '反思让你更了解自己。'),
(14, '长期目标需要每天的小行动支撑。'),
(15, '第二周即将结束，你做得很棒！'),
(16, '恭喜完成第二周！你的自律能力在提升。'),
(17, '第三周开始，继续深化你的反思。'),
(18, '每一天的记录都在帮助你成长。'),
(19, '短视行为正在减少，长期思维在增强。'),
(20, '坚持20天了，这是一个了不起的成就！'),
(21, '你的改变正在发生，虽然缓慢但很稳定。'),
(22, '延迟满足的能力是成功的关键。'),
(23, '第三周即将结束，回顾一下你的进步。'),
(24, '恭喜完成第三周！你已经坚持了一半的时间。'),
(25, '第四周开始，进入关键期。'),
(26, '习惯的养成需要时间，你做得很好。'),
(27, '每一次打卡都是对自己的承诺。'),
(28, '4周了！你的毅力令人钦佩。'),
(29, '长期主义者永远不会后悔。'),
(30, '坚持30天，你已经改变了很多。'),
(31, '第四周即将结束，继续保持。'),
(32, '恭喜完成第四周！你已经走过了一半的旅程。'),
(33, '第五周开始，你已经养成了反思的习惯。'),
(34, '每天的小进步累积成大成就。'),
(35, '短视行为越来越少，你做得很棒！'),
(36, '36天的坚持，证明了你的决心。'),
(37, '延迟满足带来的快乐是持久的。'),
(38, '你正在成为更好的自己。'),
(39, '第五周即将结束，回顾你的成长。'),
(40, '恭喜完成第五周！你的自控力在提升。'),
(41, '第六周开始，继续前进。'),
(42, '6周了！你已经建立了良好的反思习惯。'),
(43, '每一天都是新的开始。'),
(44, '长期目标越来越清晰。'),
(45, '你的努力不会白费。'),
(46, '46天的坚持，你做得非常好！'),
(47, '第六周即将结束，继续保持。'),
(48, '恭喜完成第六周！还有两周就完成了。'),
(49, '第七周开始，冲刺阶段到了。'),
(50, '50天的坚持，这是一个里程碑！'),
(51, '你已经证明了自己的能力。'),
(52, '短视行为已经大大减少。'),
(53, '延迟满足已经成为你的习惯。'),
(54, '第七周即将结束，最后一周加油！'),
(55, '恭喜完成第七周！最后一周，坚持到底！'),
(56, '恭喜完成8周挑战！你已经成功改变了自己！');
