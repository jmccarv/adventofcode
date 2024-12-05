#!/usr/bin/env perl

use v5.14;
use warnings;
use strict;
use List::Util qw(sum);

my (@lr, @left, @right);
for (<>) {
    @lr = split /\s+/;
    push @left, shift @lr;
    push @right, shift @lr;
}
say part1([@left], [@right]);
say part2([@left], [@right]);

sub part1 {
    my @right = sort @{$_[1]};
    sum map{ abs($_ - shift @right) } sort @{$_[0]};
}

sub part2 {
    my %rcounts;
    $rcounts{$_}++ for @{$_[1]};
    sum map{ $_ * ($rcounts{$_}//0) } @{$_[0]};
}
