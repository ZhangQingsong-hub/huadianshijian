-- MySQL dump 10.13  Distrib 9.2.0, for Win64 (x86_64)
--
-- Host: localhost    Database: huadianshijian
-- ------------------------------------------------------
-- Server version	9.2.0

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `addresses`
--

/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `addresses` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `recipient_name` varchar(50) COLLATE utf8mb4_unicode_ci NOT NULL,
  `phone` varchar(20) COLLATE utf8mb4_unicode_ci NOT NULL,
  `province` varchar(50) COLLATE utf8mb4_unicode_ci NOT NULL,
  `city` varchar(50) COLLATE utf8mb4_unicode_ci NOT NULL,
  `district` varchar(50) COLLATE utf8mb4_unicode_ci NOT NULL,
  `detail` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL,
  `is_default` tinyint unsigned DEFAULT '0',
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_addresses_user_id` (`user_id`)
) ENGINE=InnoDB AUTO_INCREMENT=8 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `addresses`
--

LOCK TABLES `addresses` WRITE;
/*!40000 ALTER TABLE `addresses` DISABLE KEYS */;
INSERT INTO `addresses` VALUES (1,3,'张三','13800000001','广东省','深圳市','南山区','科技园路1号',0,'2026-06-23 18:22:51.209'),(2,3,'王五','13800000003','上海市','上海市','浦东新区','陆家嘴路3号',1,'2026-06-23 18:24:43.821'),(3,2,'1','1','1','1','1','1',1,'2026-06-23 18:25:25.112'),(6,2,'3','33','3','3','3','3',0,'2026-06-23 19:29:22.599');
/*!40000 ALTER TABLE `addresses` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `cart_items`
--

/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `cart_items` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `flower_id` bigint unsigned NOT NULL,
  `quantity` bigint DEFAULT '1',
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_cart_items_user_id` (`user_id`),
  KEY `idx_cart_items_flower_id` (`flower_id`)
) ENGINE=InnoDB AUTO_INCREMENT=46 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `cart_items`
--

LOCK TABLES `cart_items` WRITE;
/*!40000 ALTER TABLE `cart_items` DISABLE KEYS */;
INSERT INTO `cart_items` VALUES (39,2,53,4,'2026-06-24 10:51:02.402'),(40,2,75,1,'2026-06-24 10:51:05.159'),(41,2,73,14,'2026-06-24 10:51:07.075'),(42,2,34,1,'2026-06-24 10:56:10.017'),(43,2,54,1,'2026-06-24 10:56:12.090'),(44,2,55,1,'2026-06-24 10:56:13.137'),(45,2,56,1,'2026-06-24 10:56:13.729');
/*!40000 ALTER TABLE `cart_items` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `categories`
--

/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `categories` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(50) COLLATE utf8mb4_unicode_ci NOT NULL,
  `description` varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT '',
  `sort_order` bigint DEFAULT '0',
  `created_at` datetime(3) DEFAULT NULL,
  `parent_id` bigint unsigned DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_categories_parent_id` (`parent_id`),
  CONSTRAINT `fk_categories_children` FOREIGN KEY (`parent_id`) REFERENCES `categories` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=57 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `categories`
--

LOCK TABLES `categories` WRITE;
/*!40000 ALTER TABLE `categories` DISABLE KEYS */;
INSERT INTO `categories` VALUES (29,'爱情鲜花','表达爱意与浪漫',1,'2026-06-23 18:12:16.724',NULL),(30,'感恩祝福','表达感恩与温馨祝福',2,'2026-06-23 18:12:16.726',NULL),(31,'庆祝道贺','庆祝开业、乔迁、升职',3,'2026-06-23 18:12:16.727',NULL),(32,'永生花礼','永不凋谢的永恒之爱',4,'2026-06-23 18:12:16.729',NULL),(33,'精致花束','混搭设计款花束',5,'2026-06-23 18:12:16.731',NULL),(34,'开业花篮','大气开业庆典花篮',6,'2026-06-23 18:12:16.731',NULL),(35,'红玫瑰花束','经典红玫瑰，热烈深情',1,'2026-06-23 18:12:16.733',29),(36,'粉玫瑰花束','温柔粉色，初恋般的心动',2,'2026-06-23 18:12:16.735',29),(37,'白玫瑰花束','纯洁无瑕的爱',3,'2026-06-23 18:12:16.737',29),(38,'康乃馨花篮','感恩母爱，温馨祝福',1,'2026-06-23 18:12:16.738',30),(39,'向日葵花束','阳光正能量，前程似锦',2,'2026-06-23 18:12:16.740',30),(40,'百合花束','百年好合，高雅祝福',3,'2026-06-23 18:12:16.742',30),(41,'郁金香花束','高贵优雅，节日庆贺',1,'2026-06-23 18:12:16.744',31),(43,'永生玫瑰花盒','恒久保存的浪漫',1,'2026-06-23 18:12:16.747',32),(45,'韩式小清新花束','韩式风格精致小花束',1,'2026-06-23 18:12:16.750',33),(47,'开业庆典花篮','传统大气开业花篮',1,'2026-06-23 18:12:16.754',34),(48,'商务花篮','简约商务风花篮',2,'2026-06-23 18:12:16.755',34),(50,'混搭花束','',2,'2026-06-24 10:48:39.000',31),(51,'香槟玫瑰花束','',3,'2026-06-24 10:48:39.000',31),(52,'永生花相框','',2,'2026-06-24 10:48:39.000',32),(53,'永生花音乐盒','',3,'2026-06-24 10:48:39.000',32),(54,'法式田园花束','',2,'2026-06-24 10:48:39.000',33),(55,'轻奢设计师花束','',3,'2026-06-24 10:48:39.000',33),(56,'节日大花篮','',3,'2026-06-24 10:48:39.000',34);
/*!40000 ALTER TABLE `categories` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `flowers`
--

/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `flowers` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(100) COLLATE utf8mb4_unicode_ci NOT NULL,
  `category_id` bigint unsigned NOT NULL,
  `main_image` varchar(500) COLLATE utf8mb4_unicode_ci DEFAULT '',
  `detail_images` text COLLATE utf8mb4_unicode_ci,
  `price` decimal(10,2) NOT NULL,
  `meaning` varchar(500) COLLATE utf8mb4_unicode_ci DEFAULT '',
  `stock` bigint DEFAULT '0',
  `sales_count` bigint DEFAULT '0',
  `status` tinyint unsigned DEFAULT '1',
  `is_recommended` tinyint unsigned DEFAULT '0',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_flowers_category_id` (`category_id`)
) ENGINE=InnoDB AUTO_INCREMENT=81 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `flowers`
--

LOCK TABLES `flowers` WRITE;
/*!40000 ALTER TABLE `flowers` DISABLE KEYS */;
INSERT INTO `flowers` VALUES (23,'红玫瑰花束',35,'/uploads/real_1.jpg','',299.00,'热烈而深情的爱意，送给最爱的TA',70,30,1,1,'2026-06-23 18:12:16.757','2026-06-24 08:33:18.890'),(24,'粉玫瑰花束',36,'/uploads/real_2.jpg','',269.00,'温柔的喜欢，如初恋般心动',61,19,1,1,'2026-06-23 18:12:16.757','2026-06-24 08:07:15.833'),(25,'白玫瑰花束',37,'/uploads/real_3.jpg','',329.00,'纯洁无瑕，我心中只有你',56,4,1,0,'2026-06-23 18:12:16.757','2026-06-24 08:07:15.836'),(26,'粉色康乃馨花篮',38,'/uploads/real_4.jpg','',199.00,'感恩有您，愿您永远美丽幸福',80,0,1,1,'2026-06-23 18:12:16.757','2026-06-23 18:12:16.757'),(27,'向日葵阳光花束',39,'/uploads/real_5.jpg','',169.00,'愿你的每一天都充满阳光与希望',100,20,1,1,'2026-06-23 18:12:16.757','2026-06-24 08:07:15.837'),(28,'白百合花束',40,'/uploads/real_6.jpg','',259.00,'纯洁高雅，百年好合',60,0,1,1,'2026-06-23 18:12:16.757','2026-06-24 10:03:57.490'),(29,'紫色郁金香花束',41,'/uploads/real_7.jpg','',329.00,'高贵优雅，永恒的祝福',50,0,1,0,'2026-06-23 18:12:16.757','2026-06-23 18:12:16.757'),(30,'混搭庆典花束',42,'/uploads/real_8.jpg','',399.00,'节日庆典，喜悦与祝福的完美表达',40,0,1,1,'2026-06-23 18:12:16.757','2026-06-24 10:04:00.383'),(31,'永生玫瑰花盒',43,'/uploads/real_9.jpg','',399.00,'永不凋谢的爱，永恒不变的心意',40,0,1,1,'2026-06-23 18:12:16.757','2026-06-24 10:03:50.057'),(32,'永生花相框摆件',44,'/uploads/real_10.jpg','',259.00,'将美好定格在时光里',30,0,1,1,'2026-06-23 18:12:16.757','2026-06-24 10:03:47.015'),(33,'韩式小清新花束',45,'/uploads/real_11.jpg','',159.00,'简约而不简单的小美好',90,0,1,1,'2026-06-23 18:12:16.757','2026-06-24 10:03:44.098'),(34,'轻奢设计师花束',46,'/uploads/real_12.jpg','',499.00,'用最精致的搭配，送给最特别的人',50,0,1,1,'2026-06-23 18:12:16.757','2026-06-24 10:03:39.231'),(35,'开业大吉花篮',47,'/uploads/real_13.jpg','',599.00,'祝开业大吉，生意兴隆，财源广进',30,0,1,1,'2026-06-23 18:12:16.757','2026-06-23 18:12:16.757'),(36,'商务庆典花篮',48,'/uploads/real_14.jpg','',799.00,'高端商务风范，气场全开',20,0,1,1,'2026-06-23 18:12:16.757','2026-06-24 10:03:30.267'),(37,'3',49,'/uploads/real_15.jpg','',3.00,'',2,1,1,1,'2026-06-23 19:59:35.233','2026-06-24 09:45:20.101'),(38,'222',35,'/uploads/real_16.jpg','',22222.00,'22',22199,23,1,1,'2026-06-23 20:02:12.231','2026-06-24 10:15:24.808'),(39,'1',35,'/uploads/real_17.jpg','',1.00,'1',1,0,1,0,'2026-06-24 10:16:37.754','2026-06-24 10:16:37.754'),(40,'粉玫瑰满天星花束',36,'/uploads/real_18.jpg',NULL,269.00,'满天的星辰，只为衬托你的美',140,14,1,0,'2026-06-24 10:47:27.000','2026-06-24 10:47:27.000'),(41,'粉玫瑰礼盒套装',36,'/uploads/real_19.jpg',NULL,329.00,'精心包装的粉色心意',152,30,1,0,'2026-06-24 10:47:28.000','2026-06-24 10:47:28.000'),(42,'白玫瑰百合花束',37,'/uploads/real_20.jpg',NULL,359.00,'纯洁与高雅的完美结合',152,40,1,0,'2026-06-24 10:47:29.000','2026-06-24 10:47:29.000'),(43,'白玫瑰满天星花束',37,'/uploads/real_21.jpg',NULL,299.00,'简约纯白，爱意无限',89,23,1,1,'2026-06-24 10:47:30.000','2026-06-24 10:47:30.000'),(44,'粉色康乃馨花束',38,'/uploads/real_22.jpg',NULL,199.00,'感恩有您，永远美丽',55,14,1,0,'2026-06-24 10:47:30.000','2026-06-24 10:47:30.000'),(45,'康乃馨满天星礼盒',38,'/uploads/real_23.jpg',NULL,239.00,'温馨祝福，满满心意',169,48,1,1,'2026-06-24 10:47:31.000','2026-06-24 10:47:31.000'),(46,'向日葵百合混搭花束',39,'/uploads/real_24.jpg',NULL,199.00,'阳光与纯洁的美好祝愿',31,27,1,1,'2026-06-24 10:47:31.000','2026-06-24 10:47:31.000'),(47,'向日葵小雏菊花篮',39,'/uploads/real_25.jpg',NULL,179.00,'一路向阳，温暖如初',126,1,1,0,'2026-06-24 10:47:32.000','2026-06-24 10:47:32.000'),(48,'白百合玫瑰花束',40,'/uploads/real_26.jpg',NULL,289.00,'百年好合，永结同心',179,22,1,0,'2026-06-24 10:47:33.000','2026-06-24 10:47:33.000'),(49,'粉百合康乃馨花束',40,'/uploads/real_27.jpg',NULL,269.00,'温馨祝福，心想事成',133,22,1,0,'2026-06-24 10:47:34.000','2026-06-24 10:47:34.000'),(50,'紫色郁金香礼盒',41,'/uploads/real_28.jpg',NULL,359.00,'高贵优雅，永恒的祝福',156,33,1,0,'2026-06-24 10:47:34.000','2026-06-24 10:47:34.000'),(51,'双色郁金香花束',41,'/uploads/real_29.jpg',NULL,399.00,'多彩人生，精彩纷呈',46,17,1,1,'2026-06-24 10:47:35.000','2026-06-24 10:47:35.000'),(52,'缤纷混搭花束',50,'/uploads/real_30.jpg',NULL,299.00,'多彩缤纷，喜悦满满',71,14,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(53,'田园风混搭花篮',50,'/uploads/real_31.jpg',NULL,259.00,'自然的田园气息',150,0,1,1,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(54,'节日混搭大花束',50,'/uploads/real_1.jpg',NULL,399.00,'节日庆典的最佳选择',79,29,1,1,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(55,'香槟玫瑰礼盒',51,'/uploads/real_2.jpg',NULL,429.00,'低调奢华，高贵不贵',66,47,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(56,'香槟玫瑰满天星',51,'/uploads/real_3.jpg',NULL,369.00,'点点星辰，浪漫温馨',35,42,1,1,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(57,'香槟玫瑰花篮',51,'/uploads/real_4.jpg',NULL,499.00,'典雅精致，品味之选',48,31,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(58,'彩虹永生玫瑰花盒',43,'/uploads/real_5.jpg',NULL,459.00,'七彩人生，永不褪色',60,33,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(59,'心形永生玫瑰花盒',43,'/uploads/real_6.jpg',NULL,399.00,'将爱封存，永不凋零',92,24,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(60,'永生花复古相框',52,'/uploads/real_7.jpg',NULL,299.00,'定格美好，留住时光',82,28,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(61,'永生花心形相框',52,'/uploads/real_8.jpg',NULL,339.00,'框住爱与回忆',37,43,1,1,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(62,'永生花立体相框摆件',52,'/uploads/real_9.jpg',NULL,379.00,'精致立体，高雅大方',42,28,1,1,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(63,'水晶球永生花音乐盒',53,'/uploads/real_10.jpg',NULL,529.00,'旋转的音乐，永恒的美丽',52,21,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(64,'旋转木马永生花音乐盒',53,'/uploads/real_11.jpg',NULL,599.00,'童话般的浪漫',32,8,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(65,'钢琴款永生花音乐盒',53,'/uploads/real_12.jpg',NULL,489.00,'优雅琴音，花开永久',31,7,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(66,'韩式迷你花束',45,'/uploads/real_13.jpg',NULL,139.00,'小巧精致，清新自然',34,29,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(67,'韩式满天星花束',45,'/uploads/real_14.jpg',NULL,179.00,'唯美简约，韩范十足',62,15,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(68,'法式薰衣草花束',54,'/uploads/real_15.jpg',NULL,289.00,'普罗旺斯的浪漫气息',110,45,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(69,'法式田园野花束',54,'/uploads/real_16.jpg',NULL,219.00,'自然的田园诗意',46,47,1,1,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(70,'法式复古玫瑰小花束',54,'/uploads/real_17.jpg',NULL,259.00,'法式优雅，复古浪漫',79,6,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(71,'黑色玫瑰设计师款',55,'/uploads/real_18.jpg',NULL,599.00,'个性独特，神秘高贵',106,43,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(72,'进口花材高级定制',55,'/uploads/real_19.jpg',NULL,899.00,'顶级花艺，专属定制',96,1,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(73,'轻奢秘境花园花束',55,'/uploads/real_20.jpg',NULL,699.00,'繁花秘境，一束惊艳',84,42,1,1,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(74,'豪华开业花篮',47,'/uploads/real_21.jpg',NULL,699.00,'大气磅礴，开业大吉',120,36,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(75,'中式复古开业花篮',47,'/uploads/real_22.jpg',NULL,799.00,'传统韵味，红红火火',131,13,1,1,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(76,'商务高脚花篮',48,'/uploads/real_23.jpg',NULL,899.00,'高端商务，气度不凡',136,38,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(77,'商务前台花篮',48,'/uploads/real_24.jpg',NULL,599.00,'精致典雅，企业形象',112,31,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(78,'春节喜庆大花篮',56,'/uploads/real_25.jpg',NULL,999.00,'红红火火过大年',132,19,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(79,'中秋团圆花篮',56,'/uploads/real_26.jpg',NULL,699.00,'花好月圆人团圆',55,3,1,0,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000'),(80,'元宵灯笼花篮',56,'/uploads/real_27.jpg',NULL,599.00,'张灯结彩，喜气洋洋',120,14,1,1,'2026-06-24 10:49:28.000','2026-06-24 10:49:28.000');
/*!40000 ALTER TABLE `flowers` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `order_items`
--

/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `order_items` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `order_id` bigint unsigned NOT NULL,
  `flower_id` bigint unsigned NOT NULL,
  `flower_name` varchar(100) COLLATE utf8mb4_unicode_ci NOT NULL,
  `flower_image` varchar(500) COLLATE utf8mb4_unicode_ci DEFAULT '',
  `quantity` bigint NOT NULL,
  `price` decimal(10,2) NOT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_order_items_order_id` (`order_id`),
  KEY `idx_order_items_flower_id` (`flower_id`),
  CONSTRAINT `fk_orders_items` FOREIGN KEY (`order_id`) REFERENCES `orders` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=26 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `order_items`
--

LOCK TABLES `order_items` WRITE;
/*!40000 ALTER TABLE `order_items` DISABLE KEYS */;
INSERT INTO `order_items` VALUES (1,1,24,'粉玫瑰花束','/static/flowers/rose-pink.jpg',1,269.00,'2026-06-23 18:26:19.710'),(2,2,23,'红玫瑰花束','/static/flowers/rose-red.jpg',2,299.00,'2026-06-23 18:32:16.004'),(3,3,23,'红玫瑰花束','/static/flowers/rose-red.jpg',10,299.00,'2026-06-23 19:06:46.204'),(4,3,24,'粉玫瑰花束','/static/flowers/rose-pink.jpg',1,269.00,'2026-06-23 19:06:46.204'),(5,3,25,'白玫瑰花束','/static/flowers/rose-white.jpg',1,329.00,'2026-06-23 19:06:46.204'),(6,3,27,'向日葵阳光花束','/static/flowers/sunflower.jpg',1,169.00,'2026-06-23 19:06:46.204'),(7,4,23,'红玫瑰花束','/static/flowers/rose-red.jpg',1,299.00,'2026-06-23 19:09:46.188'),(8,5,27,'向日葵阳光花束','/static/flowers/sunflower.jpg',1,169.00,'2026-06-23 19:13:05.057'),(9,6,23,'红玫瑰花束','/static/flowers/rose-red.jpg',6,299.00,'2026-06-23 19:21:14.441'),(10,6,24,'粉玫瑰花束','/static/flowers/rose-pink.jpg',1,269.00,'2026-06-23 19:21:14.441'),(11,6,25,'白玫瑰花束','/static/flowers/rose-white.jpg',1,329.00,'2026-06-23 19:21:14.441'),(12,7,23,'红玫瑰花束','/static/flowers/rose-red.jpg',7,299.00,'2026-06-23 19:32:41.467'),(13,8,23,'红玫瑰花束','/static/flowers/rose-red.jpg',2,299.00,'2026-06-23 19:45:45.865'),(14,8,27,'向日葵阳光花束','/static/flowers/sunflower.jpg',17,169.00,'2026-06-23 19:45:45.865'),(15,8,24,'粉玫瑰花束','/static/flowers/rose-pink.jpg',12,269.00,'2026-06-23 19:45:45.865'),(16,8,25,'白玫瑰花束','/static/flowers/rose-white.jpg',1,329.00,'2026-06-23 19:45:45.865'),(17,9,38,'222','http://localhost:8080/uploads/1782216122338401900.jpg',21,22222.00,'2026-06-23 20:32:02.385'),(18,10,23,'红玫瑰花束','/uploads/1782215441498835200.jpg',1,299.00,'2026-06-24 08:07:15.843'),(19,10,24,'粉玫瑰花束','/static/flowers/rose-pink.jpg',4,269.00,'2026-06-24 08:07:15.843'),(20,10,25,'白玫瑰花束','/static/flowers/rose-white.jpg',1,329.00,'2026-06-24 08:07:15.843'),(21,10,27,'向日葵阳光花束','/static/flowers/sunflower.jpg',1,169.00,'2026-06-24 08:07:15.843'),(22,10,38,'222','http://localhost:8080/uploads/1782216122338401900.jpg',1,22222.00,'2026-06-24 08:07:15.843'),(23,11,38,'222','http://localhost:8080/uploads/1782216122338401900.jpg',1,22222.00,'2026-06-24 08:33:18.891'),(24,11,37,'3','/uploads/1782215970816079900.jpg',1,3.00,'2026-06-24 08:33:18.891'),(25,11,23,'红玫瑰花束','/uploads/1782215441498835200.jpg',1,299.00,'2026-06-24 08:33:18.891');
/*!40000 ALTER TABLE `order_items` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `orders`
--

/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `orders` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `order_no` varchar(32) COLLATE utf8mb4_unicode_ci NOT NULL,
  `user_id` bigint unsigned NOT NULL,
  `address_snapshot` text COLLATE utf8mb4_unicode_ci,
  `delivery_date` date DEFAULT NULL,
  `greeting_msg` varchar(500) COLLATE utf8mb4_unicode_ci DEFAULT '',
  `total_amount` decimal(10,2) NOT NULL,
  `status` tinyint unsigned DEFAULT '0',
  `express_company` varchar(50) COLLATE utf8mb4_unicode_ci DEFAULT '',
  `express_no` varchar(50) COLLATE utf8mb4_unicode_ci DEFAULT '',
  `paid_at` datetime(3) DEFAULT NULL,
  `shipped_at` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `points_used` bigint DEFAULT '0',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_orders_order_no` (`order_no`),
  KEY `idx_orders_user_id` (`user_id`)
) ENGINE=InnoDB AUTO_INCREMENT=12 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `orders`
--

LOCK TABLES `orders` WRITE;
/*!40000 ALTER TABLE `orders` DISABLE KEYS */;
INSERT INTO `orders` VALUES (1,'HDSJ202606231826197082939002',2,'{\"city\":\"1\",\"detail\":\"1\",\"district\":\"1\",\"phone\":\"1\",\"province\":\"1\",\"recipient_name\":\"1\"}','2026-06-28','',264.00,1,'','','2026-06-23 19:26:38.240',NULL,'2026-06-23 18:26:19.708','2026-06-23 19:26:38.240',500),(2,'HDSJ202606231832160037804002',2,'{\"city\":\"1\",\"detail\":\"1\",\"district\":\"1\",\"phone\":\"1\",\"province\":\"1\",\"recipient_name\":\"1\"}','2026-06-27','',598.00,1,'','','2026-06-23 19:07:15.903',NULL,'2026-06-23 18:32:16.004','2026-06-23 19:07:15.903',0),(3,'HDSJ202606231906462026584002',2,'{\"city\":\"1\",\"detail\":\"1\",\"district\":\"1\",\"phone\":\"1\",\"province\":\"1\",\"recipient_name\":\"1\"}','2026-06-27','',3753.00,1,'','','2026-06-23 19:07:11.633',NULL,'2026-06-23 19:06:46.203','2026-06-23 19:07:11.633',400),(4,'HDSJ202606231909461864952002',2,'{\"city\":\"1\",\"detail\":\"1\",\"district\":\"1\",\"phone\":\"1\",\"province\":\"1\",\"recipient_name\":\"1\"}','2026-06-28','',299.00,1,'','','2026-06-23 19:12:35.434',NULL,'2026-06-23 19:09:46.186','2026-06-23 19:12:35.434',0),(5,'HDSJ202606231913050558580002',2,'{\"city\":\"1\",\"detail\":\"1\",\"district\":\"1\",\"phone\":\"1\",\"province\":\"1\",\"recipient_name\":\"1\"}','2026-06-28','',169.00,1,'','','2026-06-23 19:21:25.623',NULL,'2026-06-23 19:13:05.056','2026-06-23 19:21:25.623',0),(6,'HDSJ202606231921144400551002',2,'{\"city\":\"1\",\"detail\":\"1\",\"district\":\"1\",\"phone\":\"1\",\"province\":\"1\",\"recipient_name\":\"1\"}','2026-06-28','',2391.00,1,'','','2026-06-23 19:21:23.217',NULL,'2026-06-23 19:21:14.440','2026-06-23 19:21:23.217',100),(7,'HDSJ202606231932414662091002',2,'{\"city\":\"1\",\"detail\":\"1\",\"district\":\"1\",\"phone\":\"1\",\"province\":\"1\",\"recipient_name\":\"1\"}','2026-07-03','',2093.00,4,'w','w','2026-06-23 19:32:47.088','2026-06-23 19:35:30.318','2026-06-23 19:32:41.466','2026-06-23 19:39:47.037',0),(8,'HDSJ202606231945458637009002',2,'{\"city\":\"1\",\"detail\":\"1\",\"district\":\"1\",\"phone\":\"1\",\"province\":\"1\",\"recipient_name\":\"1\"}','2026-06-27','',7028.00,1,'','','2026-06-23 19:45:54.175',NULL,'2026-06-23 19:45:45.864','2026-06-23 19:45:54.175',0),(9,'HDSJ202606232032023835116002',2,'{\"city\":\"1\",\"detail\":\"1\",\"district\":\"1\",\"phone\":\"1\",\"province\":\"1\",\"recipient_name\":\"1\"}','2026-06-28','',466662.00,1,'','','2026-06-23 20:32:12.832',NULL,'2026-06-23 20:32:02.384','2026-06-23 20:32:12.832',0),(10,'HDSJ202606240807158404723002',2,'{\"city\":\"1\",\"detail\":\"1\",\"district\":\"1\",\"phone\":\"1\",\"province\":\"1\",\"recipient_name\":\"1\"}','2026-06-28','',24095.00,1,'','','2026-06-24 08:07:22.820',NULL,'2026-06-24 08:07:15.840','2026-06-24 08:07:22.820',0),(11,'HDSJ202606240833188902034002',2,'{\"city\":\"1\",\"detail\":\"1\",\"district\":\"1\",\"phone\":\"1\",\"province\":\"1\",\"recipient_name\":\"1\"}','2026-08-13','222222222222222222222222222222222222222222',22524.00,1,'','','2026-06-24 08:33:29.509',NULL,'2026-06-24 08:33:18.890','2026-06-24 08:33:29.509',0);
/*!40000 ALTER TABLE `orders` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `reviews`
--

/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `reviews` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `order_id` bigint unsigned NOT NULL,
  `user_id` bigint unsigned NOT NULL,
  `flower_id` bigint unsigned NOT NULL,
  `rating` tinyint unsigned NOT NULL,
  `content` varchar(1000) COLLATE utf8mb4_unicode_ci DEFAULT '',
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_reviews_order_id` (`order_id`),
  KEY `idx_reviews_user_id` (`user_id`),
  KEY `idx_reviews_flower_id` (`flower_id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `reviews`
--

LOCK TABLES `reviews` WRITE;
/*!40000 ALTER TABLE `reviews` DISABLE KEYS */;
INSERT INTO `reviews` VALUES (1,7,2,23,3,'','2026-06-23 19:39:47.024');
/*!40000 ALTER TABLE `reviews` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `users`
--

/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `users` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `username` varchar(50) COLLATE utf8mb4_unicode_ci NOT NULL,
  `password_hash` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL,
  `phone` varchar(20) COLLATE utf8mb4_unicode_ci NOT NULL,
  `avatar` varchar(500) COLLATE utf8mb4_unicode_ci DEFAULT '',
  `points` bigint DEFAULT '0',
  `member_level` tinyint unsigned DEFAULT '0',
  `role` varchar(20) COLLATE utf8mb4_unicode_ci DEFAULT 'user',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_users_phone` (`phone`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `users`
--

LOCK TABLES `users` WRITE;
/*!40000 ALTER TABLE `users` DISABLE KEYS */;
INSERT INTO `users` VALUES (1,'张青松','$2a$10$qFQYelatrmyk9eZ.9dEVI.jcMSd6IsiHXY08od3rfVTIkvjfhPJEW','18272813432','',0,0,'admin','2026-06-23 15:24:59.613','2026-06-23 15:24:59.613'),(2,'张青松','$2a$10$xracUTAV.ZBwpZzWBkHPD.JvnddVaq.J68J3qsInf8OpmfDoPPnIC','123456','',529874,3,'user','2026-06-23 15:53:15.688','2026-06-24 08:33:29.511'),(3,'testuser','$2a$10$wLtEPdOYVOadqBFp14fIP./IypGu2LVFg/Npjdn9mckIwWvNmqdQi','13900001111','',999999,3,'user','2026-06-23 18:22:07.442','2026-06-23 19:35:51.973');
/*!40000 ALTER TABLE `users` ENABLE KEYS */;
UNLOCK TABLES;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2026-06-24 14:45:59
