<?php

namespace Backlink;

final class Info
{
    public const VERSION = '0.1.0';
    public const WEBSITE = 'https://www.happyhorse20.com';

    public static function getInfo(): array
    {
        return [
            'name' => 'happyhorse20_com',
            'version' => self::VERSION,
            'website' => self::WEBSITE,
            'description' => 'Metadata package for https://www.happyhorse20.com.',
        ];
    }

    public static function getPlatformUrl(): string
    {
        return self::WEBSITE;
    }
}
