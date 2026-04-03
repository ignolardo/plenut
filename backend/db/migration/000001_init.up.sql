USE plenut_service;
CREATE TABLE `courses` (
    `id` int unsigned NOT NULL AUTO_INCREMENT,
    `title` varchar(100) DEFAULT '',
    `desc` varchar(255) DEFAULT '',
    `thumbnail_url` varchar(255) DEFAULT '',
    `modified_by` varchar(100) DEFAULT '',
    `is_del` tinyint unsigned DEFAULT '0' COMMENT ' 01',
    `state` tinyint unsigned DEFAULT '1' COMMENT ' 01',
    PRIMARY KEY (`id`)
);