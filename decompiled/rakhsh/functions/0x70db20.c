// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.(*rawConn).finishWrite
// address: 0x70db20
// body: available
// range: 0x70db20-0x70dbdb inclusive
// range: 0x70dbe0-0x70dc64 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a622e0 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/raw_linux.go:121
   Golang stacktrace signature: func pxcloud-next/internal/carrier.(*rawConn).finishWrite(8, 8, 8,
   8, struct? {8, 8}) ???
   Golang signature [params_missing, return_info_missing]: func (*rawConn) finishWrite(???) ???
   Golang method in type {@address 007fd8e0 *carrier.rawConn} */

undefined1  [24]
pxcloud-next/internal/carrier::pxcloud_next_internal_carrier___rawConn__finishWrite
          (pxcloud_next_internal_carrier_rawConn *self)

{
  func___F *_context;
  undefined1 auVar1 [24];
  undefined1 auVar2 [24];
  bool bVar3;
  int in_RCX;
  uint in_RBX;
  error_itab *in_RSI;
  int in_RDI;
  unsafe_Pointer in_R8;
  error err;
  error target;
  undefined1 uStack0000000000000000;
  pxcloud_next_internal_carrier_rawConn *self_spill;
  uint uStack0000000000000010;
  error_itab *peStack0000000000000028;
  unsafe_Pointer pvStack0000000000000030;
  
  uStack0000000000000010 = in_RBX;
  peStack0000000000000028 = in_RSI;
  pvStack0000000000000030 = in_R8;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  if (in_RDI == 0) {
    err.data = pvStack0000000000000030;
    err.tab = peStack0000000000000028;
    target.data = &DAT_008395f8;
    target.tab = (error_itab *)&syscall::syscall_Errno__implements__error__itab;
    bVar3 = errors::errors_Is(err,target);
  }
  else {
    bVar3 = false;
  }
  if (bVar3 != false) {
    LOCK();
    (self->writeDrops).v = (self->writeDrops).v + 1;
    UNLOCK();
    if (self->onWriteDrop != (func__ *)0x0) {
      _context = self->onWriteDrop->F;
      (*_context)((func__ *)_context);
    }
    return ZEXT824(uStack0000000000000010);
  }
  if (peStack0000000000000028 != (error_itab *)0x0) {
    auVar2._8_8_ = pvStack0000000000000030;
    auVar2._0_8_ = peStack0000000000000028;
    auVar2._16_8_ = 0;
    return auVar2 << 0x40;
  }
  if (in_RDI == in_RCX) {
    return ZEXT824(uStack0000000000000010);
  }
  auVar1._8_8_ = PTR_gostr_short_write_00b259e8;
  auVar1._0_8_ = PTR__errors_errorString__implements__error__itab_00b259e0;
  auVar1._16_8_ = 0;
  return auVar1 << 0x40;
}

