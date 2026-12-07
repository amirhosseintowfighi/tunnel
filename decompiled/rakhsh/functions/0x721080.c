// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.OpenTUN
// address: 0x721080
// body: available
// range: 0x721080-0x721776 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a65238 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/tun_linux.go:14
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.OpenTUN() ??? */

undefined1  [24] pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_OpenTUN(void)

{
  undefined1 auVar1 [24];
  undefined1 auVar2 [24];
  undefined1 auVar3 [24];
  undefined1 auVar4 [24];
  undefined1 auVar5 [24];
  string name;
  string val;
  uintptr uVar6;
  uintptr extraout_RAX;
  os_exec_Cmd *self;
  uint8 *puVar7;
  errors_errorString *peVar8;
  undefined8 extraout_RCX;
  int iVar9;
  int extraout_RBX;
  int iVar10;
  internal_abi_SliceType **ppiVar11;
  internal_abi_SliceType *piVar12;
  internal_abi_SliceType *piVar13;
  string sVar14;
  undefined1 auVar15 [16];
  string format;
  error eVar16;
  string name_00;
  string format_00;
  error eVar17;
  __byte val_00;
  multireturn_os_FileInfo_error_ mVar18;
  multireturn___uint8_error_ mVar19;
  __any a;
  __any a_00;
  string a0;
  internal_abi_SliceType **in_stack_00000058;
  int in_stack_00000060;
  undefined8 in_stack_00000068;
  undefined8 in_stack_00000070;
  int64 in_stack_00000078;
  undefined8 in_stack_000000e0;
  undefined8 in_stack_000000e8;
  internal_abi_SliceType *local_248;
  internal_abi_SliceType *piStack_240;
  internal_abi_SliceType *local_238;
  internal_abi_SliceType *piStack_230;
  internal_abi_SliceType *piStack_228;
  internal_abi_SliceType *local_220;
  internal_abi_SliceType *piStack_218;
  internal_abi_SliceType *local_210;
  internal_abi_SliceType *piStack_208;
  internal_abi_SliceType *piStack_200;
  uintptr local_1f8;
  internal_abi_ITab *local_1f0;
  error_itab *local_1e8;
  int local_1e0;
  int local_1d8;
  int local_1d0;
  os_File *local_1c8;
  undefined *local_1c0;
  unsafe_Pointer local_1b8;
  uint8 *local_1b0;
  internal_abi_SliceType *local_1a8;
  internal_abi_SliceType *piStack_1a0;
  internal_abi_SliceType *local_198;
  internal_abi_SliceType *piStack_190;
  undefined *local_188;
  undefined8 uStack_180;
  undefined *local_178;
  undefined8 uStack_170;
  undefined *local_168;
  undefined8 uStack_160;
  internal_abi_SliceType **local_158;
  int iStack_150;
  undefined *local_148;
  undefined8 uStack_140;
  string local_138;
  undefined *local_128;
  undefined8 uStack_120;
  undefined *local_118;
  undefined8 uStack_110;
  undefined *local_108;
  undefined8 uStack_100;
  undefined8 local_f8;
  undefined8 uStack_f0;
  undefined *local_e8;
  undefined8 uStack_e0;
  internal_abi_SliceType **local_d8;
  int iStack_d0;
  string local_c8;
  undefined *local_b8;
  undefined8 uStack_b0;
  undefined *local_a8;
  undefined8 uStack_a0;
  internal_abi_SliceType **local_98;
  int iStack_90;
  undefined *local_88;
  undefined8 uStack_80;
  undefined8 local_78;
  undefined8 uStack_70;
  __string local_68;
  undefined **ppuStack_50;
  undefined8 local_48;
  undefined8 uStack_40;
  undefined **local_38;
  undefined8 uStack_30;
  undefined8 local_28;
  internal_abi_SliceType *local_20;
  internal_abi_SliceType *piStack_18;
  __string *local_10;
  
  piVar12 = (internal_abi_SliceType *)0x0;
  piVar13 = (internal_abi_SliceType *)0x0;
  while (&local_1f0 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  sVar14.len = in_stack_00000060;
  sVar14.str = (char *)in_stack_00000058;
  a0.len = 0xf;
  a0.str = "/sys/class/net/";
  sVar14 = runtime::runtime_concatstring2((runtime_tmpBuf *)0x0,a0,sVar14);
  mVar18 = os::os_Stat(sVar14);
  if (mVar18.~r1.tab == (error_itab *)0x0) {
    val.len = in_stack_00000060;
    val.str = (char *)in_stack_00000058;
    local_20 = piVar12;
    piStack_18 = piVar13;
    piStack_18 = runtime::runtime_convTstring(val);
    local_20 = (internal_abi_SliceType *)&string___String_type;
    format.len = 0x2e;
    format.str = "interface %s already exists; refusing takeover";
    a.len = 1;
    a.array = (any *)&local_20;
    a.cap = 1;
    eVar16 = fmt::fmt_errorf(format,a);
    if (eVar16.tab == (error_itab *)0x0) {
      peVar8 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
      (peVar8->s).len = 0x2e;
      (peVar8->s).str = "interface %s already exists; refusing takeover";
      eVar16.data = peVar8;
      eVar16.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
    }
    auVar4._16_8_ = 0;
    auVar4._0_8_ = eVar16.tab;
    auVar4._8_8_ = eVar16.data;
    return auVar4 << 0x40;
  }
  golang.org/x/sys/unix::golang_org_x_sys_unix_openat
            (0xffffffffffffff9c,"/dev/net/tun",0xc,0x80802,0);
  if (extraout_RBX != 0) {
    auVar3._8_8_ = extraout_RCX;
    auVar3._0_8_ = extraout_RBX;
    auVar3._16_8_ = 0;
    return auVar3 << 0x40;
  }
  local_1f8 = extraout_RAX;
  if (in_stack_00000060 < 0x10) {
    local_248 = piVar12;
    piStack_240 = piVar13;
    local_238 = piVar12;
    piStack_230 = piVar12;
    piStack_228 = piVar13;
    if (in_stack_00000058 != &local_248) {
      runtime::runtime_memmove(&local_248);
    }
    ppiVar11 = &local_220;
    local_220 = local_248;
    piStack_218 = piStack_240;
    local_210 = local_238;
    piStack_208 = piStack_230;
    piStack_200 = piStack_228;
    local_1f0 = (internal_abi_ITab *)0x0;
    local_1c0 = (undefined *)0x0;
  }
  else {
    local_1f0 = &syscall::syscall_Errno__implements__error__itab;
    ppiVar11 = (internal_abi_SliceType **)0x0;
    local_1c0 = &DAT_0083a988;
  }
  uVar6 = local_1f8;
  if (local_1f0 != (internal_abi_ITab *)0x0) {
    golang.org/x/sys/unix::golang_org_x_sys_unix_Close(local_1f8);
    auVar2._8_8_ = local_1c0;
    auVar2._0_8_ = local_1f0;
    auVar2._16_8_ = 0;
    return auVar2 << 0x40;
  }
  ppiVar11[2] = piVar12;
  ppiVar11[3] = piVar13;
  ppiVar11[3] = piVar12;
  ppiVar11[4] = piVar13;
  *(undefined2 *)(ppiVar11 + 2) = 0x9001;
  auVar15 = golang.org/x/sys/unix::golang_org_x_sys_unix_ioctlPtr(uVar6,0x400454ca,ppiVar11);
  local_1c0 = auVar15._8_8_;
  local_1f0 = auVar15._0_8_;
  if (local_1f0 != (internal_abi_ITab *)0x0) {
    golang.org/x/sys/unix::golang_org_x_sys_unix_Close(local_1f8);
    auVar1._8_8_ = local_1c0;
    auVar1._0_8_ = local_1f0;
    auVar1._16_8_ = 0;
    return auVar1 << 0x40;
  }
  name.len = in_stack_00000060;
  name.str = (char *)in_stack_00000058;
  local_1c8 = os::os_newFileFromNewFile(local_1f8,name);
  local_138 = internal/strconv::internal_strconv_FormatInt(in_stack_00000078,10);
  local_10 = &local_68;
  local_c8.len = 4;
  local_c8.str = &DAT_0081f654;
  uStack_b0 = 3;
  local_b8 = &DAT_0081f51c;
  uStack_a0 = 3;
  local_a8 = &DAT_0081f51f;
  iStack_90 = in_stack_00000060;
  local_98 = in_stack_00000058;
  uStack_80 = 5;
  local_88 = &DAT_0081f885;
  uStack_70 = in_stack_000000e8;
  local_78 = in_stack_000000e0;
  local_68.len = 6;
  local_68.cap = 6;
  local_68.array = &local_c8;
  uStack_110 = 4;
  local_118 = &DAT_0081f674;
  uStack_100 = 3;
  local_108 = &DAT_0081f522;
  uStack_f0 = in_stack_00000070;
  local_f8 = in_stack_00000068;
  uStack_e0 = 3;
  local_e8 = &DAT_0081f51f;
  iStack_d0 = in_stack_00000060;
  local_d8 = in_stack_00000058;
  local_48 = 5;
  uStack_40 = 5;
  ppuStack_50 = &local_118;
  uStack_180 = 4;
  local_188 = &DAT_0081f654;
  uStack_170 = 3;
  local_178 = &DAT_0081f51c;
  uStack_160 = 3;
  local_168 = &DAT_0081f51f;
  iStack_150 = in_stack_00000060;
  local_158 = in_stack_00000058;
  uStack_140 = 3;
  local_148 = &DAT_0081f525;
  uStack_120 = 2;
  local_128 = &DAT_0081f451;
  uStack_30 = 7;
  local_28 = 7;
  local_38 = &local_188;
  local_1d0 = 0;
  while( true ) {
    if (2 < local_1d0) {
      return ZEXT824(local_1c8);
    }
    name_00.len = 2;
    name_00.str = "ip";
    self = os/exec::os_exec_Command(name_00,*local_10);
    mVar19 = os/exec::os_exec___Cmd__CombinedOutput(self);
    local_1b8 = mVar19.~r1.data;
    local_1e8 = mVar19.~r1.tab;
    if (local_1e8 != (error_itab *)0x0) break;
    local_10 = local_10 + 1;
    local_1d0 = local_1d0 + 1;
  }
  puVar7 = mVar19.~r0.array;
  iVar9 = mVar19.~r0.cap;
  iVar10 = mVar19.~r0.len;
  if (local_1c8 != (os_File *)0x0) {
    local_1e0 = mVar19.~r0.len;
    local_1d8 = mVar19.~r0.cap;
    local_1b0 = mVar19.~r0.array;
    os::os___file__close(local_1c8->file);
    puVar7 = local_1b0;
    iVar9 = local_1d8;
    iVar10 = local_1e0;
  }
  val_00.len = iVar10;
  val_00.array = puVar7;
  val_00.cap = iVar9;
  local_1a8 = piVar12;
  piStack_1a0 = piVar13;
  local_198 = piVar12;
  piStack_190 = piVar13;
  piStack_1a0 = runtime::runtime_convTslice(val_00);
  local_1a8 = &__uint8___Slice_type;
  if (local_1e8 == (error_itab *)0x0) {
    local_198 = (internal_abi_SliceType *)0x0;
  }
  else {
    local_198 = (internal_abi_SliceType *)local_1e8->Type;
  }
  piStack_190 = local_1b8;
  format_00.len = 0x15;
  format_00.str = "configure TUN: %s: %w";
  a_00.len = 2;
  a_00.array = (any *)&local_1a8;
  a_00.cap = 2;
  eVar17 = fmt::fmt_errorf(format_00,a_00);
  if (eVar17.tab == (error_itab *)0x0) {
    peVar8 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar8->s).len = 0x15;
    (peVar8->s).str = "configure TUN: %s: %w";
    eVar17.data = peVar8;
    eVar17.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
  }
  auVar5._16_8_ = 0;
  auVar5._0_8_ = eVar17.tab;
  auVar5._8_8_ = eVar17.data;
  return auVar5 << 0x40;
}

