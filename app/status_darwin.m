#import <Cocoa/Cocoa.h>
#import "_cgo_export.h"

@interface ShieldController : NSObject
@property(nonatomic, retain) NSStatusItem *item;
@property(nonatomic) BOOL waiting;
@end

static ShieldController *shield;

@implementation ShieldController
- (void)clicked:(id)sender {
    if (self.waiting) return;
    self.waiting = YES;
    requestShieldMenu();
}

- (void)performItem:(NSMenuItem *)sender {
    NSArray *args = sender.representedObject;
    shieldAction((char *)[args[0] UTF8String], (char *)[args[1] UTF8String]);
}

- (NSMenuItem *)add:(NSString *)title to:(NSMenu *)menu action:(NSString *)action list:(NSString *)key {
    NSMenuItem *row = [menu addItemWithTitle:title action:@selector(performItem:) keyEquivalent:@""];
    row.target = self;
    row.representedObject = @[action, key];
    return row;
}

- (void)populate:(NSMenu *)menu data:(NSDictionary *)data {
    [self add:data[@"Open"] to:menu action:@"open" list:@""].keyEquivalent = @"o";
    if ([data[@"Ready"] boolValue])
        [self add:data[@"New"] to:menu action:@"new" list:@""];
    for (NSString *group in @[@"On", @"Off"]) {
        BOOL active = [group isEqual:@"On"];
        NSArray *lists = data[group];
        if (!active && !lists.count) continue;
        [menu addItem:[NSMenuItem separatorItem]];
        [menu addItemWithTitle:data[active ? @"Active" : @"Inactive"] action:nil keyEquivalent:@""];
        if (!lists.count) [menu addItemWithTitle:data[@"Empty"] action:nil keyEquivalent:@""];
        for (NSDictionary *list in lists) {
            NSMenuItem *row = [menu addItemWithTitle:list[@"Name"] action:nil keyEquivalent:@""];
            unsigned rgb = 0x888888;
            NSString *color = list[@"Color"];
            if (color.length == 7) [[NSScanner scannerWithString:[color substringFromIndex:1]] scanHexInt:&rgb];
            row.image = [NSImage imageWithSize:NSMakeSize(14,14) flipped:NO drawingHandler:^BOOL(NSRect rect) {
                [[NSColor colorWithSRGBRed:(rgb>>16)/255.0 green:((rgb>>8)&255)/255.0 blue:(rgb&255)/255.0 alpha:1] set];
                NSBezierPath *dot = [NSBezierPath bezierPathWithOvalInRect:NSInsetRect(rect,2,2)];
                if (active) [dot fill]; else [dot stroke];
                return YES;
            }];
            NSMenu *sub = [[[NSMenu alloc] initWithTitle:row.title] autorelease];
            [sub addItemWithTitle:list[@"Status"] action:nil keyEquivalent:@""];
            [self add:data[@"Add"] to:sub action:@"add" list:list[@"ID"]];
            [self add:data[@"List"] to:sub action:@"list" list:list[@"ID"]];
            row.submenu = sub;
        }
    }
    [menu addItem:[NSMenuItem separatorItem]];
    NSMenuItem *mode = [menu addItemWithTitle:data[@"Mode"] action:nil keyEquivalent:@""];
    mode.image = [NSImage imageWithSize:NSMakeSize(14,14) flipped:NO drawingHandler:^BOOL(NSRect rect) {
        [NSColor.systemBlueColor setFill];
        [[NSBezierPath bezierPathWithOvalInRect:NSInsetRect(rect,2,2)] fill];
        return YES;
    }];
    [menu addItemWithTitle:data[@"About"] action:@selector(orderFrontStandardAboutPanel:) keyEquivalent:@""].target = NSApp;
    [menu addItemWithTitle:data[@"Quit"] action:@selector(terminate:) keyEquivalent:@"q"].target = NSApp;
}
@end

// Same 48 by 54 artwork as LOGO in frontend/base.js. Draw at the display's
// scale so the moon stays sharp when the menu bar moves between displays.
static NSImage *moonShield(void) {
    NSImage *image = [NSImage imageWithSize:NSMakeSize(16, 18) flipped:YES drawingHandler:^BOOL(NSRect rect) {
        [NSGraphicsContext saveGraphicsState];
        NSAffineTransform *scale = [NSAffineTransform transform];
        [scale scaleBy:rect.size.height / 54.0];
        [scale concat];

        NSBezierPath *path = [NSBezierPath bezierPath];
        [path moveToPoint:NSMakePoint(24, 1)];
        [path lineToPoint:NSMakePoint(46, 9)];
        [path lineToPoint:NSMakePoint(46, 24)];
        [path curveToPoint:NSMakePoint(24, 53) controlPoint1:NSMakePoint(46, 38) controlPoint2:NSMakePoint(37, 47)];
        [path curveToPoint:NSMakePoint(2, 24) controlPoint1:NSMakePoint(11, 47) controlPoint2:NSMakePoint(2, 38)];
        [path lineToPoint:NSMakePoint(2, 9)];
        [path closePath];
        [path addClip];
        [[NSColor colorWithSRGBRed:31/255.0 green:138/255.0 blue:76/255.0 alpha:1] setFill];
        NSRectFill(NSMakeRect(0, 0, 48, 54));
        [[NSColor colorWithWhite:0 alpha:0.14] setFill];
        NSRectFillUsingOperation(NSMakeRect(24, 0, 24, 54), NSCompositingOperationSourceOver);

        [[NSBezierPath bezierPathWithOvalInRect:NSMakeRect(12, 16, 22, 22)] addClip];
        NSBezierPath *moon = [NSBezierPath bezierPathWithRect:NSMakeRect(0, 0, 48, 54)];
        [moon appendBezierPathWithOvalInRect:NSMakeRect(19.5, 12.5, 20, 20)];
        moon.windingRule = NSWindingRuleEvenOdd;
        [[NSColor colorWithSRGBRed:242/255.0 green:201/255.0 blue:76/255.0 alpha:1] setFill];
        [moon fill];
        [NSGraphicsContext restoreGraphicsState];
        return YES;
    }];
    image.accessibilityDescription = @"Extra Blocker";
    return image;
}

void installShield(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        shield = [ShieldController new];
        shield.item = [NSStatusBar.systemStatusBar statusItemWithLength:NSSquareStatusItemLength];
        NSStatusBarButton *button = shield.item.button;
        button.image = moonShield();
        button.toolTip = @"Extra Blocker";
        button.target = shield;
        button.action = @selector(clicked:);
    });
}

void showShieldMenu(const char *json) {
    NSData *bytes = [[NSData alloc] initWithBytes:json length:strlen(json)];
    dispatch_async(dispatch_get_main_queue(), ^{
        NSDictionary *data = [NSJSONSerialization JSONObjectWithData:bytes options:0 error:NULL];
        NSMenu *menu = [[[NSMenu alloc] initWithTitle:@"Extra Blocker"] autorelease];
        [shield populate:menu data:data];
        NSStatusBarButton *button = shield.item.button;
        [button highlight:YES];
        [menu popUpMenuPositioningItem:nil atLocation:NSMakePoint(0, button.isFlipped ? NSMaxY(button.bounds) : NSMinY(button.bounds)) inView:button];
        [button highlight:NO];
        shield.waiting = NO;
    });
    [bytes release];
}
