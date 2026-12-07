// rea decompile_all
// name: main.certificateStamp
// address: 0x6e39c0
// body: available
// range: 0x6e39c0-0x6e3c8f inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x6e3c66 to 0x47bea0 runtime.panicunsafestringlen (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Ghidra Listing reports a terminal call at 0x6e3c6b to 0x47bee0 runtime.panicunsafestringnilptr (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_certificateStamp(main_GoConfig c,string ~r0)

{
  code *pcVar1;
  int *extraout_RAX;
  int *piVar2;
  int extraout_RAX_00;
  void *extraout_RAX_01;
  void *extraout_RAX_02;
  void *oldPtr;
  undefined8 extraout_RAX_03;
  undefined8 extraout_RAX_04;
  int iVar3;
  int extraout_RCX;
  uint extraout_RCX_00;
  uint oldCap;
  int extraout_RCX_01;
  undefined8 extraout_RBX;
  uint extraout_RBX_00;
  void *x;
  undefined1 *puVar4;
  undefined1 *unaff_RBP;
  undefined1 *puVar5;
  undefined8 *puVar6;
  void *in_RDI;
  void *extraout_RDI;
  int extraout_R8;
  uint newLen;
  int *extraout_R11;
  int *extraout_R11_00;
  int unaff_R14;
  undefined8 in_XMM15_Qa;
  undefined8 in_XMM15_Qb;
  undefined1 auVar7 [16];
  uintptr s_itab;
  uint8 *s_data;
  
code_r0x006e39c0:
                    /* Unresolved local var: strings.Builder * &b@[???] */
  puVar4 = (undefined1 *)register0x00000020;
  puVar5 = unaff_RBP;
  if (*(undefined1 **)(unaff_R14 + 0x10) < (undefined1 *)((int)register0x00000020 + -0x40)) {
    puVar5 = (undefined1 *)((int)register0x00000020 + -8);
    *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
    *(undefined8 *)((int)register0x00000020 + -200) = 0x6e39f0;
    runtime_mallocgcSmallScanNoHeaderSC4(0x20,(internal_abi_Type *)&DAT_00aa3c28,true,in_RDI);
    puVar4 = (undefined1 *)((int)register0x00000020 + -0xc0);
    *(int **)((int)register0x00000020 + -0x10) = extraout_RAX;
                    /* Unresolved local var: string p@[???] */
    puVar6 = (undefined8 *)((int)register0x00000020 + -0x50);
    *puVar6 = in_XMM15_Qa;
    *(undefined8 *)((int)register0x00000020 + -0x48) = in_XMM15_Qb;
    *(undefined8 *)((int)register0x00000020 + -0x40) = in_XMM15_Qa;
    *(undefined8 *)((int)register0x00000020 + -0x38) = in_XMM15_Qb;
    *(undefined8 *)((int)register0x00000020 + -0x48) =
         *(undefined8 *)((int)register0x00000020 + 0x78);
    *(undefined8 *)((int)register0x00000020 + -0x50) =
         *(undefined8 *)((int)register0x00000020 + 0x70);
    *(undefined8 *)((int)register0x00000020 + -0x38) =
         *(undefined8 *)((int)register0x00000020 + 0x88);
    *(undefined8 *)((int)register0x00000020 + -0x40) =
         *(undefined8 *)((int)register0x00000020 + 0x80);
    iVar3 = 0;
    piVar2 = extraout_RAX;
    do {
      if (1 < iVar3) {
        if ((uint)piVar2[2] <= (uint)-piVar2[1]) {
          return;
        }
        if (piVar2[1] == 0) {
                    /* WARNING: Subroutine does not return */
          *(undefined8 *)((int)register0x00000020 + -200) = 0x6e3c70;
          runtime_panicunsafestringnilptr();
        }
                    /* WARNING: Subroutine does not return */
        *(undefined8 *)((int)register0x00000020 + -200) = 0x6e3c6b;
        runtime_panicunsafestringlen();
      }
      *(int *)((int)register0x00000020 + -0x68) = iVar3;
      *(undefined8 **)((int)register0x00000020 + -0x58) = puVar6;
                    /* Unresolved local var: io/fs.FileInfo s@[???]
                       Unresolved local var: error err@[???] */
      *(undefined8 *)((int)register0x00000020 + -200) = 0x6e3a85;
      os_Stat(*(string *)((int)register0x00000020 + -0xc0),
              *(io_fs_FileInfo *)((int)register0x00000020 + -0xb0),
              *(error *)((int)register0x00000020 + -0xa0));
      if (extraout_RCX == 0) {
        *(int *)((int)register0x00000020 + -0x80) = extraout_RAX_00;
        *(undefined8 *)((int)register0x00000020 + -0x60) = extraout_RBX;
        pcVar1 = *(code **)(extraout_RAX_00 + 0x20);
        *(undefined8 *)((int)register0x00000020 + -200) = 0x6e3b59;
        auVar7 = (*pcVar1)(extraout_RBX);
        iVar3 = auVar7._8_8_;
        if ((int)auVar7._0_8_ < 0) {
          iVar3 = ((auVar7._0_8_ & 0x7fffffffffffffff) >> 0x1e) + 0xdd7b17f80;
        }
        pcVar1 = *(code **)(*(int *)((int)register0x00000020 + -0x80) + 0x38);
        *(int *)((int)register0x00000020 + -0x88) =
             iVar3 * 1000000000 + (int)(sdword)(auVar7._0_4_ & 0x3fffffff) + -0x5e4dfc14c2e60000;
        *(undefined8 *)((int)register0x00000020 + -200) = 0x6e3bac;
        auVar7 = (*pcVar1)(*(undefined8 *)((int)register0x00000020 + -0x60));
        *(int *)((int)register0x00000020 + -0x78) = auVar7._0_8_;
        *(undefined8 *)((int)register0x00000020 + -0x30) = in_XMM15_Qa;
        *(undefined8 *)((int)register0x00000020 + -0x28) = in_XMM15_Qb;
        *(undefined8 *)((int)register0x00000020 + -0x20) = in_XMM15_Qa;
        *(undefined8 *)((int)register0x00000020 + -0x18) = in_XMM15_Qb;
        *(undefined8 *)((int)register0x00000020 + -200) = 0x6e3bcc;
        runtime_convT64(*(uint64 *)((int)register0x00000020 + -0x88),auVar7._8_8_);
        *(undefined **)((int)register0x00000020 + -0x30) = &DAT_00a8a8d8;
        *(undefined8 *)((int)register0x00000020 + -0x28) = extraout_RAX_03;
        *(undefined8 *)((int)register0x00000020 + -200) = 0x6e3bed;
        runtime_convT64(*(uint64 *)((int)register0x00000020 + -0x78),x);
        *(undefined **)((int)register0x00000020 + -0x20) = &DAT_00a8a8d8;
        *(undefined8 *)((int)register0x00000020 + -0x18) = extraout_RAX_04;
        *(undefined8 *)((int)register0x00000020 + -200) = 0x6e3c35;
        fmt_Fprintf(*(io_Writer *)((int)register0x00000020 + -0xc0),
                    *(string *)((int)register0x00000020 + -0xb0),
                    *(__interface___ *)((int)register0x00000020 + -0xa0),0xad1098,
                    *(error *)((int)register0x00000020 + -0x88));
        piVar2 = *(int **)((int)register0x00000020 + -0x10);
      }
      else {
        piVar2 = *(int **)((int)register0x00000020 + -0x10);
        if ((int *)*piVar2 == (int *)0x0) {
          if (runtime_writeBarrier._0_4_ != 0) {
            *(undefined8 *)((int)register0x00000020 + -200) = 0x6e3ac5;
            runtime_gcWriteBarrier2();
            *extraout_R11 = (int)piVar2;
            extraout_R11[1] = extraout_R8;
          }
          *piVar2 = (int)piVar2;
        }
        else if (piVar2 != (int *)*piVar2) goto LAB_006e3c70;
        oldCap = piVar2[3];
        iVar3 = piVar2[2];
        newLen = iVar3 + 8;
        oldPtr = (void *)piVar2[1];
        if (oldCap < newLen) {
          *(int *)((int)register0x00000020 + -0x70) = iVar3;
          *(undefined8 *)((int)register0x00000020 + -200) = 0x6e3afe;
          runtime_growslice(oldPtr,newLen,oldCap,8,(internal_abi_Type *)&DAT_00a8a798,
                            *(runtime_slice *)((int)register0x00000020 + -0xc0));
          piVar2 = *(int **)((int)register0x00000020 + -0x10);
          iVar3 = *(int *)((int)register0x00000020 + -0x70);
          oldPtr = extraout_RAX_01;
          oldCap = extraout_RCX_00;
          newLen = extraout_RBX_00;
        }
        *(undefined8 *)((int)oldPtr + iVar3) = 0x3b676e697373696d;
        piVar2[2] = newLen;
        piVar2[3] = oldCap;
        if (runtime_writeBarrier._0_4_ != 0) {
          *(undefined8 *)((int)register0x00000020 + -200) = 0x6e3b36;
          runtime_gcWriteBarrier2();
          *extraout_R11_00 = (int)extraout_RAX_02;
          extraout_R11_00[1] = extraout_RCX_01;
          oldPtr = extraout_RAX_02;
        }
        piVar2[1] = (int)oldPtr;
      }
      puVar6 = (undefined8 *)(*(int *)((int)register0x00000020 + -0x58) + 0x10);
      iVar3 = *(int *)((int)register0x00000020 + -0x68) + 1;
    } while( true );
  }
  goto LAB_006e3c86;
LAB_006e3c70:
  *(undefined8 *)((int)register0x00000020 + -200) = 0x6e3c85;
  runtime_gopanic(*(interface___ *)((int)register0x00000020 + -0xc0));
LAB_006e3c86:
  *(undefined8 *)(puVar4 + -8) = 0x6e3c8b;
  runtime_morestack_noctxt();
  register0x00000020 = (BADSPACEBASE *)puVar4;
  unaff_RBP = puVar5;
  in_RDI = extraout_RDI;
  goto code_r0x006e39c0;
}

