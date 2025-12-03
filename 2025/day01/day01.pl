#!/usr/bin/env perl

($dial, $p1, $p2) = (50, 0, 0);

while (<>) {
    $dp = $dial;
    eval substr($_,0,1)."(".substr($_,1).")";
    if ($dial < 1) {
        $p2 += int($dial/-100)+1-($dp == 0);
    } elsif ($dial > 99) {
        $p2 += int($dial/100);
    }
    $dial %= 100;
    $p1 += $dial == 0;
}
printf "p1: %d\np2: %d\n", $p1, $p2;

sub L { $dial -= shift }
sub R { $dial += shift }
sub x { printf "%s: d=%3d dp=%3d p1=%d p2=%d\n", shift, $dial, $dp, $p1, $p2; }
