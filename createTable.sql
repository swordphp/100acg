/*
100ACG / HappyBlog 建表脚本(MySQL / MariaDB)
*********************************************************************
说明:
  - 程序启动时会通过 GORM AutoMigrate 自动补表/补列,本文件用于手工初始化或对照表结构。
  - 请与 models/ 下的模型字段保持同步;新增字段或表时,记得更新本文件。
*/

/*!40101 SET NAMES utf8mb4 */;

/*!40101 SET SQL_MODE=''*/;

/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

/*Table structure for table `happyblog_settings` */

CREATE TABLE `happyblog_settings` (
  `id` bigint(32) NOT NULL AUTO_INCREMENT COMMENT 'index',
  `configGroup` varchar(20) NOT NULL,
  `configName` varchar(20) NOT NULL,
  `configValue` varchar(100) NOT NULL,
  `configOrder` int(10) NOT NULL DEFAULT 1,
  `configType` enum('string','image') NOT NULL DEFAULT 'string',
  PRIMARY KEY (`id`),
  UNIQUE KEY `group_configKey` (`configGroup`,`configName`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

/*Table structure for table `happyblog_tblAlbum` */

CREATE TABLE `happyblog_tblAlbum` (
  `id` int(10) NOT NULL AUTO_INCREMENT COMMENT 'the index key',
  `albumName` varchar(20) NOT NULL COMMENT 'the name of Album',
  `isPublic` tinyint(1) DEFAULT 1 COMMENT 'wheather public',
  `articleTotal` int(10) NOT NULL DEFAULT 0 COMMENT 'total articles',
  `authorId` int(10) NOT NULL COMMENT 'the Album author',
  `createTime` datetime DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='album list';

/*Table structure for table `happyblog_tblAlbumRe` */

CREATE TABLE `happyblog_tblAlbumRe` (
  `id` bigint(32) NOT NULL AUTO_INCREMENT COMMENT 'index id',
  `articleId` int(10) NOT NULL COMMENT 'articleId',
  `albumId` int(10) NOT NULL COMMENT 'albumId',
  PRIMARY KEY (`id`),
  KEY `ablum_article` (`albumId`,`articleId`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='relation article and album';

/*Table structure for table `happyblog_tblArticle` */

CREATE TABLE `happyblog_tblArticle` (
  `id` bigint(32) NOT NULL AUTO_INCREMENT COMMENT 'the index key',
  `title` varchar(100) NOT NULL COMMENT 'the article title',
  `content` longtext DEFAULT NULL COMMENT 'content',
  `contentType` varchar(16) DEFAULT 'markdown' COMMENT 'markdown | html(rich text)',
  `pubStatus` tinyint(1) NOT NULL DEFAULT 0 COMMENT 'publish status',
  `visibility` varchar(16) NOT NULL DEFAULT 'member' COMMENT 'visibility: public | member | private',
  `createTime` datetime DEFAULT NULL COMMENT 'create time',
  `updateTime` datetime DEFAULT NULL COMMENT 'update time',
  `authorId` int(10) DEFAULT NULL COMMENT 'author id',
  `independPage` tinyint(1) DEFAULT 2 COMMENT 'wheather page independ',
  `allowComment` tinyint(1) NOT NULL DEFAULT 1 COMMENT '1=allow comments, 0=closed',
  `brief` varchar(100) DEFAULT NULL COMMENT 'article describe info',
  `keywords` varchar(50) DEFAULT NULL COMMENT 'article key words',
  `headimage` varchar(200) DEFAULT NULL COMMENT 'article head image',
  `uri` varchar(100) DEFAULT NULL COMMENT 'user define uri',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

/*Table structure for table `happyblog_tblGallery` */

CREATE TABLE `happyblog_tblGallery` (
  `id` bigint(32) NOT NULL AUTO_INCREMENT COMMENT 'the index key',
  `title` varchar(120) NOT NULL DEFAULT '' COMMENT 'gallery title',
  `description` varchar(500) DEFAULT '' COMMENT 'gallery description',
  `articleId` int(10) NOT NULL DEFAULT 0 COMMENT 'linked article id, 0 = standalone',
  `authorId` int(10) DEFAULT NULL COMMENT 'author id',
  `visibility` varchar(16) NOT NULL DEFAULT 'member' COMMENT 'visibility: public | member | private',
  `createTime` datetime DEFAULT NULL COMMENT 'create time',
  `updateTime` datetime DEFAULT NULL COMMENT 'update time',
  PRIMARY KEY (`id`),
  KEY `idx_gallery_article` (`articleId`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

/*Table structure for table `happyblog_tblGalleryImage` */

CREATE TABLE `happyblog_tblGalleryImage` (
  `id` bigint(32) NOT NULL AUTO_INCREMENT COMMENT 'the index key',
  `galleryId` int(10) NOT NULL COMMENT 'gallery id',
  `url` varchar(512) NOT NULL DEFAULT '' COMMENT 'image url',
  `sort` int(10) NOT NULL DEFAULT 0 COMMENT 'display order',
  PRIMARY KEY (`id`),
  KEY `idx_gallery_image_gallery` (`galleryId`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

/*Table structure for table `happyblog_tblGalleryTag` */

CREATE TABLE `happyblog_tblGalleryTag` (
  `galleryId` int(10) NOT NULL COMMENT 'gallery id',
  `tagId` int(10) NOT NULL COMMENT 'tag id',
  PRIMARY KEY (`galleryId`, `tagId`),
  KEY `idx_gallery_tag_tag` (`tagId`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

/*Table structure for table `happyblog_tblTag` */

CREATE TABLE `happyblog_tblTag` (
  `id` int(10) NOT NULL AUTO_INCREMENT COMMENT 'the index key',
  `tagName` varchar(20) NOT NULL COMMENT 'the tag name',
  `createTime` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `tagname` (`tagName`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

/*Table structure for table `happyblog_tblUser` */

CREATE TABLE `happyblog_tblUser` (
  `id` int(10) NOT NULL AUTO_INCREMENT COMMENT 'the index key',
  `accountEmail` varchar(100) NOT NULL COMMENT 'the account email address',
  `accountPassword` char(32) NOT NULL COMMENT 'the password with salt',
  `nickName` varchar(50) NOT NULL COMMENT 'the nickName',
  `role` varchar(16) NOT NULL DEFAULT 'member' COMMENT 'admin | member',
  `createTime` datetime DEFAULT NULL,
  `updateTime` datetime DEFAULT NULL,
  `lastLogin` datetime DEFAULT NULL,
  `headImageUri` varchar(200) NOT NULL DEFAULT '' COMMENT 'the headimage uri',
  `tagline` varchar(200) DEFAULT '' COMMENT 'one-line tagline shown on member wall',
  `emailVerify` tinyint(1) DEFAULT 0 COMMENT 'wheather the email valid',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_accountEmail` (`accountEmail`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

/*Table structure for table `happylblog_tblTagRe` */

CREATE TABLE `happylblog_tblTagRe` (
  `id` bigint(32) NOT NULL AUTO_INCREMENT COMMENT 'index id',
  `articleId` int(10) NOT NULL COMMENT 'articleId',
  `tagId` int(10) DEFAULT NULL COMMENT 'tagId',
  PRIMARY KEY (`id`),
  UNIQUE KEY `tags_articleid` (`tagId`,`articleId`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='relation tag and article';

/*Table structure for table `happyblog_tblComment` */

CREATE TABLE `happyblog_tblComment` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `articleId` int(10) NOT NULL COMMENT 'article id',
  `userId` int(10) NOT NULL COMMENT 'comment author',
  `content` text NOT NULL COMMENT 'comment content (plain text)',
  `createTime` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_comment_article` (`articleId`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='article comments';

/*Table structure for table `happyblog_tblInviteCode` */

CREATE TABLE `happyblog_tblInviteCode` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `code` varchar(16) NOT NULL COMMENT 'invite code',
  `creatorId` int(10) NOT NULL COMMENT 'member who created the code',
  `used` tinyint(1) NOT NULL DEFAULT 0 COMMENT '1=already used',
  `usedBy` int(10) NOT NULL DEFAULT 0 COMMENT 'user id who used it',
  `createTime` datetime DEFAULT NULL,
  `usedTime` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_invite_code` (`code`),
  KEY `idx_invite_creator` (`creatorId`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='member invite codes';

/*Table structure for table `happyblog_tblActivity` */

CREATE TABLE `happyblog_tblActivity` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `title` varchar(200) NOT NULL,
  `cover` varchar(500) DEFAULT NULL,
  `summary` varchar(500) DEFAULT NULL,
  `content` text DEFAULT NULL COMMENT 'markdown',
  `location` varchar(200) DEFAULT NULL,
  `mode` varchar(16) NOT NULL DEFAULT 'work' COMMENT 'work | simple',
  `status` varchar(16) NOT NULL DEFAULT 'normal' COMMENT 'normal | flaked | postponed (locked)',
  `startTime` datetime NOT NULL COMMENT 'activity start time',
  `endTime` datetime DEFAULT NULL COMMENT 'event end (simple mode)',
  `signupStart` datetime DEFAULT NULL COMMENT 'sign-up start; null = createTime',
  `signupEnd` datetime DEFAULT NULL COMMENT 'sign-up deadline',
  `submitEnd` datetime DEFAULT NULL COMMENT 'work submission deadline',
  `voteEnd` datetime DEFAULT NULL COMMENT 'voting deadline',
  `createTime` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_activity_start` (`startTime`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='club activities';

/*Table structure for table `happyblog_tblActivitySignup` */

CREATE TABLE `happyblog_tblActivitySignup` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `activityId` int(10) NOT NULL,
  `userId` int(10) NOT NULL,
  `createTime` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_activity_signup` (`activityId`,`userId`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='activity sign-ups';

/*Table structure for table `happyblog_tblActivityWork` */

CREATE TABLE `happyblog_tblActivityWork` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `activityId` int(10) NOT NULL,
  `userId` int(10) NOT NULL COMMENT 'one work per member per activity; negative ids mark imported historical works',
  `authorName` varchar(100) DEFAULT NULL COMMENT 'display name for imported historical works',
  `baseVotes` int(10) NOT NULL DEFAULT 0 COMMENT 'votes carried over from historical activities',
  `title` varchar(200) NOT NULL,
  `cover` varchar(500) DEFAULT NULL,
  `link` varchar(500) DEFAULT NULL,
  `content` text DEFAULT NULL COMMENT 'work description',
  `createTime` datetime DEFAULT NULL,
  `updateTime` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_activity_work` (`activityId`,`userId`),
  KEY `idx_work_activity` (`activityId`),
  KEY `idx_work_user` (`userId`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='activity works';

/*Table structure for table `happyblog_tblActivityVote` */

CREATE TABLE `happyblog_tblActivityVote` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `activityId` int(10) NOT NULL,
  `workId` int(10) NOT NULL,
  `userId` int(10) NOT NULL COMMENT 'one vote per member per activity',
  `createTime` datetime DEFAULT NULL,
  `updateTime` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_activity_vote` (`activityId`,`userId`),
  KEY `idx_vote_activity` (`activityId`),
  KEY `idx_vote_work` (`workId`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='activity votes';

/*Table structure for table `happyblog_tblArticleReaction` */

CREATE TABLE `happyblog_tblArticleReaction` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `articleId` int(10) NOT NULL,
  `userId` int(10) NOT NULL,
  `kind` varchar(8) NOT NULL COMMENT 'like | dislike',
  `createTime` datetime DEFAULT NULL,
  `updateTime` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_article_reaction` (`articleId`,`userId`),
  KEY `idx_reaction_article` (`articleId`),
  KEY `idx_reaction_user` (`userId`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='article likes / dislikes';

/*Table structure for table `happyblog_tblArticleGift` */

CREATE TABLE `happyblog_tblArticleGift` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `articleId` int(10) NOT NULL,
  `userId` int(10) NOT NULL,
  `giftType` varchar(16) NOT NULL COMMENT 'flower | cake | beer | star | heart | crown',
  `createTime` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_gift_article` (`articleId`),
  KEY `idx_gift_user` (`userId`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='article gifts';

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;
