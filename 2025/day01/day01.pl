#!/usr/bin/env perl

my $dial = 50;
my $p1 = 0;
while (<>) {
    eval substr($_,0,1)."(".substr($_,1).")";
    $p1 += $dial == 0;
}
print "$p1\n";

sub L { $dial = ($dial - shift) % 100 }
sub R { $dial = ($dial + shift) % 100 }
